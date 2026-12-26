package user

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/mock"
)

func TestProvision_Refresh(t *testing.T) {
	tests := []struct {
		name        string
		stored      User
		claims      IdentityClaims
		wantRefresh bool
		wantEmail   *string
		wantName    *string
	}{
		{
			name:        "new user, claims equal stored: no refresh",
			stored:      User{ID: "u1", Email: strPtr("a@x.com"), DisplayName: strPtr("A"), Role: RoleLearner},
			claims:      IdentityClaims{Subject: "s1", Email: strPtr("a@x.com"), DisplayName: strPtr("A")},
			wantRefresh: false,
			wantEmail:   strPtr("a@x.com"),
			wantName:    strPtr("A"),
		},
		{
			name:        "no claims: stored values kept, no refresh",
			stored:      User{ID: "u1", Email: strPtr("a@x.com"), DisplayName: strPtr("A"), Role: RoleLearner},
			claims:      IdentityClaims{Subject: "s1"},
			wantRefresh: false,
			wantEmail:   strPtr("a@x.com"),
			wantName:    strPtr("A"),
		},
		{
			name:        "email changed: refresh with new email, stored name kept",
			stored:      User{ID: "u1", Email: strPtr("old@x.com"), DisplayName: strPtr("A"), Role: RoleLearner},
			claims:      IdentityClaims{Subject: "s1", Email: strPtr("new@x.com")},
			wantRefresh: true,
			wantEmail:   strPtr("new@x.com"),
			wantName:    strPtr("A"),
		},
		{
			name:        "name changed, email claim missing: stored email is not cleared",
			stored:      User{ID: "u1", Email: strPtr("a@x.com"), DisplayName: strPtr("Old"), Role: RoleLearner},
			claims:      IdentityClaims{Subject: "s1", DisplayName: strPtr("New")},
			wantRefresh: true,
			wantEmail:   strPtr("a@x.com"),
			wantName:    strPtr("New"),
		},
		{
			name:        "stored fields are null, claims present: refresh fills them",
			stored:      User{ID: "u1", Role: RoleLearner},
			claims:      IdentityClaims{Subject: "s1", Email: strPtr("a@x.com"), DisplayName: strPtr("A")},
			wantRefresh: true,
			wantEmail:   strPtr("a@x.com"),
			wantName:    strPtr("A"),
		},
		{
			name:        "stored fields are null, no claims: stays null, no refresh",
			stored:      User{ID: "u1", Role: RoleLearner},
			claims:      IdentityClaims{Subject: "s1"},
			wantRefresh: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// The mock fails the test on an unexpected call and, at cleanup, on a
			// missing one.
			repo := NewMockUserRepository(t)
			repo.EXPECT().ProvisionUser(mock.Anything, tc.claims.Subject, tc.claims.Email, tc.claims.DisplayName).
				Return(tc.stored, nil).Once()
			if tc.wantRefresh {
				// Both fields must carry real values, never a nil that could erase data.
				repo.EXPECT().RefreshProfile(mock.Anything, tc.stored.ID, tc.wantEmail, tc.wantName).
					Return(nil).Once()
			}
			p := NewUserProvisioner(repo)

			got, err := p.Provision(context.Background(), tc.claims)
			if err != nil {
				t.Fatalf("Provision() error = %v", err)
			}

			if got.ID != tc.stored.ID || got.Role != tc.stored.Role {
				t.Fatalf("user = %+v, want id %q role %q", got, tc.stored.ID, tc.stored.Role)
			}
			assertStringPtr(t, got.Email, tc.wantEmail)
			assertStringPtr(t, got.DisplayName, tc.wantName)
		})
	}
}

func TestProvision_ProvisionError(t *testing.T) {
	dbErr := errors.New("connection refused")
	repo := NewMockUserRepository(t)
	// No RefreshProfile expectation: calling it after a failure fails the test.
	repo.EXPECT().ProvisionUser(mock.Anything, "s1", mock.Anything, mock.Anything).
		Return(User{}, dbErr).Once()
	p := NewUserProvisioner(repo)

	got, err := p.Provision(context.Background(), IdentityClaims{Subject: "s1", Email: strPtr("a@x.com")})
	if !errors.Is(err, dbErr) {
		t.Fatalf("error = %v, want wrapping %v", err, dbErr)
	}
	if got != (User{}) {
		t.Fatalf("user = %+v, want zero value on error", got)
	}
}

func TestProvision_RefreshError(t *testing.T) {
	dbErr := errors.New("connection reset")
	repo := NewMockUserRepository(t)
	repo.EXPECT().ProvisionUser(mock.Anything, "s1", mock.Anything, mock.Anything).
		Return(User{ID: "u1", Email: strPtr("old@x.com"), Role: RoleLearner}, nil).Once()
	repo.EXPECT().RefreshProfile(mock.Anything, "u1", mock.Anything, mock.Anything).
		Return(dbErr).Once()
	p := NewUserProvisioner(repo)

	got, err := p.Provision(context.Background(), IdentityClaims{Subject: "s1", Email: strPtr("new@x.com")})
	if !errors.Is(err, dbErr) {
		t.Fatalf("error = %v, want wrapping %v", err, dbErr)
	}
	if got != (User{}) {
		t.Fatalf("user = %+v, want zero value on error", got)
	}
}
