package auth0

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json/v2"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/auth0/go-jwt-middleware/v3/core"

	"github.com/ITA-Internship/GoJudge/internal/core/auth"
	"github.com/ITA-Internship/GoJudge/internal/core/user"
)

const (
	testIssuer   = "https://example.us.auth0.com/"
	testAudience = "https://gojudge-api"
)

type validatorTestRig struct {
	privKey *rsa.PrivateKey
	cfg     Config
}

func newValidatorTestRig(t *testing.T) *validatorTestRig {
	t.Helper()

	privKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate test RSA key: %v", err)
	}

	return &validatorTestRig{
		privKey: privKey,
		cfg:     DefaultConfig(testIssuer, testAudience),
	}
}

func (r *validatorTestRig) newValidator(t *testing.T, keyFunc KeyFunc) *Validator {
	t.Helper()

	if keyFunc == nil {
		pub := &r.privKey.PublicKey
		keyFunc = func(context.Context) (any, error) { return pub, nil }
	}
	v, err := NewValidator(r.cfg, keyFunc)
	if err != nil {
		t.Fatalf("NewValidator: %v", err)
	}
	return v
}

func signRS256(t *testing.T, key *rsa.PrivateKey, header, claims map[string]any) string {
	t.Helper()

	if header == nil {
		header = map[string]any{"alg": "RS256", "typ": "JWT"}
	}

	headerJSON, err := json.Marshal(header)
	if err != nil {
		t.Fatalf("marshal header: %v", err)
	}
	claimsJSON, err := json.Marshal(claims)
	if err != nil {
		t.Fatalf("marshal claims: %v", err)
	}

	signingInput := base64.RawURLEncoding.EncodeToString(headerJSON) + "." +
		base64.RawURLEncoding.EncodeToString(claimsJSON)

	digest := sha256.Sum256([]byte(signingInput))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}

	return signingInput + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func validClaimsMap(now time.Time) map[string]any {
	return map[string]any{
		"sub":   "auth0|user-123",
		"iss":   testIssuer,
		"aud":   []string{testAudience},
		"iat":   now.Add(-1 * time.Minute).Unix(),
		"exp":   now.Add(15 * time.Minute).Unix(),
		"email": "learner@example.com",
		"name":  "  Jane Learner  ",
	}
}

func TestNewValidator_Errors(t *testing.T) {
	pub := &newValidatorTestRig(t).privKey.PublicKey
	keyFunc := func(context.Context) (any, error) { return pub, nil }

	t.Run("invalid config", func(t *testing.T) {
		if _, err := NewValidator(Config{}, keyFunc); err == nil {
			t.Fatal("expected error for invalid config, got nil")
		}
	})

	t.Run("nil keyFunc", func(t *testing.T) {
		cfg := DefaultConfig(testIssuer, testAudience)
		if _, err := NewValidator(cfg, nil); err == nil {
			t.Fatal("expected error for nil keyFunc, got nil")
		}
	})
}

func TestValidator_ValidTokenAndNormalization(t *testing.T) {
	rig := newValidatorTestRig(t)
	v := rig.newValidator(t, nil)

	claims := validClaimsMap(time.Now())
	claims["https://gojudge-api/roles"] = []string{"administrator", "Adminisrator"}
	claims["role"] = "administrator"

	token := signRS256(t, rig.privKey, nil, claims)
	got, err := v.ValidateToken(context.Background(), token)
	if err != nil {
		t.Fatalf("ValidateToken() error = %v, want nil", err)
	}
	if got.Subject != "auth0|user-123" {
		t.Fatalf("Subject = %q, want %q", got.Subject, "auth0|user-123")
	}
	if got.Email == nil || *got.Email != "learner@example.com" {
		t.Fatalf("Email = %v, want learner@example.com", got.Email)
	}
	if got.DisplayName == nil || *got.DisplayName != "Jane Learner" {
		t.Fatalf("DisplayName = %v, want Jane Learner", got.DisplayName)
	}
}

func TestValidator_ErrorMapping(t *testing.T) {
	rig := newValidatorTestRig(t)
	v := rig.newValidator(t, nil)

	otherKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate second RSA key: %v", err)
	}

	now := time.Now()
	validToken := signRS256(t, rig.privKey, nil, validClaimsMap(now))
	tamperedToken := validToken[:len(validToken)-6] + "TAMPER"

	expiredClaims := validClaimsMap(now)
	expiredClaims["exp"] = now.Add(-10 * time.Minute).Unix()

	wrongIssClaims := validClaimsMap(now)
	wrongIssClaims["iss"] = "https://wrong-issuer.example.com/"

	wrongAudClaims := validClaimsMap(now)
	wrongAudClaims["aud"] = []string{"https://wrong-audience"}

	missingSubClaims := validClaimsMap(now)
	delete(missingSubClaims, "sub")

	whitespaceSubClaims := validClaimsMap(now)
	whitespaceSubClaims["sub"] = "   "

	nullByteSubClaims := validClaimsMap(now)
	nullByteSubClaims["sub"] = "auth0|user\x001"

	overlongSubClaims := validClaimsMap(now)
	overlongSubClaims["sub"] = strings.Repeat("a", user.MaxSubjectLen+1)

	noneHeader := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none","typ":"JWT"}`))
	nonePayload := base64.RawURLEncoding.EncodeToString([]byte(`{"sub":"auth0|1","iss":"` + testIssuer + `","aud":["` + testAudience + `"]}`))
	algNoneToken := noneHeader + "." + nonePayload + "."

	tests := []struct {
		name    string
		token   string
		wantErr error
	}{
		{
			name:    "malformed token",
			token:   "not-a-jwt",
			wantErr: auth.ErrInvalidToken,
		},
		{
			name:    "tampered signature",
			token:   tamperedToken,
			wantErr: auth.ErrInvalidSignature,
		},
		{
			name:    "signed with wrong key",
			token:   signRS256(t, otherKey, nil, validClaimsMap(now)),
			wantErr: auth.ErrInvalidSignature,
		},
		{
			name:    "expired token",
			token:   signRS256(t, rig.privKey, nil, expiredClaims),
			wantErr: auth.ErrTokenExpired,
		},
		{
			name:    "wrong issuer",
			token:   signRS256(t, rig.privKey, nil, wrongIssClaims),
			wantErr: auth.ErrInvalidIssuer,
		},
		{
			name:    "wrong audience",
			token:   signRS256(t, rig.privKey, nil, wrongAudClaims),
			wantErr: auth.ErrInvalidAudience,
		},
		{
			name:    "missing subject",
			token:   signRS256(t, rig.privKey, nil, missingSubClaims),
			wantErr: auth.ErrMissingSubject,
		},
		{
			name:    "whitespace subject",
			token:   signRS256(t, rig.privKey, nil, whitespaceSubClaims),
			wantErr: auth.ErrMissingSubject,
		},
		{
			name:    "null byte subject",
			token:   signRS256(t, rig.privKey, nil, nullByteSubClaims),
			wantErr: auth.ErrMissingSubject,
		},
		{
			name:    "subject exceeds max length",
			token:   signRS256(t, rig.privKey, nil, overlongSubClaims),
			wantErr: auth.ErrMissingSubject,
		},
		{
			name:    "alg none rejected",
			token:   algNoneToken,
			wantErr: auth.ErrInvalidToken,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := v.ValidateToken(context.Background(), tc.token)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ValidateToken() err = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestValidator_JWKSUnavailable(t *testing.T) {
	rig := newValidatorTestRig(t)
	v := rig.newValidator(t, func(context.Context) (any, error) {
		return nil, auth.ErrJWKSUnavailable
	})

	token := signRS256(t, rig.privKey, nil, validClaimsMap(time.Now()))
	_, err := v.ValidateToken(context.Background(), token)
	if !errors.Is(err, auth.ErrJWKSUnavailable) {
		t.Fatalf("err = %v, want ErrJWKSUnavailable", err)
	}
}

func TestValidator_TypedErrorClassification(t *testing.T) {
	tests := []struct {
		name           string
		err            error
		wantMapped     error
		wantUnknownKey bool
	}{
		{
			name:           "plain error mentioning keywords does not misclassify",
			err:            errors.New("unexpected expired audience issuer signature key kid failure"),
			wantMapped:     auth.ErrInvalidToken,
			wantUnknownKey: false,
		},
		{
			name:           "validation error with key not found triggers unknown-key refresh",
			err:            core.NewValidationError(core.ErrorCodeJWKSKeyNotFound, "missing kid", nil),
			wantMapped:     auth.ErrInvalidSignature,
			wantUnknownKey: true,
		},
		{
			name:           "validation error with invalid signature does not trigger unknown-key refresh",
			err:            core.NewValidationError(core.ErrorCodeInvalidSignature, "bad sig", rsa.ErrVerification),
			wantMapped:     auth.ErrInvalidSignature,
			wantUnknownKey: false,
		},
		{
			name:           "generic validation error wrapping rsa verification maps to invalid signature without refresh",
			err:            core.NewValidationError(core.ErrorCodeTokenMalformed, "failed to verify", rsa.ErrVerification),
			wantMapped:     auth.ErrInvalidSignature,
			wantUnknownKey: false,
		},
		{
			name:           "jwks fetch failure mentioning key does not trigger unknown-key refresh",
			err:            core.NewValidationError(core.ErrorCodeJWKSFetchFailed, "key endpoint failed", auth.ErrJWKSUnavailable),
			wantMapped:     auth.ErrJWKSUnavailable,
			wantUnknownKey: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := mapValidationError(tc.err); !errors.Is(got, tc.wantMapped) {
				t.Fatalf("mapValidationError(%v) = %v, want %v", tc.err, got, tc.wantMapped)
			}
			if got := isUnknownKeyError(tc.err); got != tc.wantUnknownKey {
				t.Fatalf("isUnknownKeyError(%v) = %v, want %v", tc.err, got, tc.wantUnknownKey)
			}
		})
	}
}
