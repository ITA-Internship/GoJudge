package user

import (
	"context"
	"errors"
	"testing"
)

type refreshCall struct {
	id          string
	email       *string
	displayName *string
}

// fakeUserRepo returns a preset stored user and records what Provision asks it to do.
type fakeUserRepo struct {
	stored       User
	provisionErr error
	refreshErr   error

	gotSubject   string
	refreshCalls []refreshCall
}

func (f *fakeUserRepo) ProvisionUser(_ context.Context, subject string, _, _ *string) (User, error) {
	f.gotSubject = subject
	if f.provisionErr != nil {
		return User{}, f.provisionErr
	}
	return f.stored, nil
}

func (f *fakeUserRepo) RefreshProfile(_ context.Context, id string, email, displayName *string) error {
	f.refreshCalls = append(f.refreshCalls, refreshCall{id: id, email: email, displayName: displayName})
	return f.refreshErr
}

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
			repo := &fakeUserRepo{stored: tc.stored}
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

			if repo.gotSubject != tc.claims.Subject {
				t.Fatalf("repo subject = %q, want %q", repo.gotSubject, tc.claims.Subject)
			}
			wantCalls := 0
			if tc.wantRefresh {
				wantCalls = 1
			}
			if len(repo.refreshCalls) != wantCalls {
				t.Fatalf("refresh calls = %d, want %d", len(repo.refreshCalls), wantCalls)
			}
			if tc.wantRefresh {
				call := repo.refreshCalls[0]
				if call.id != tc.stored.ID {
					t.Fatalf("refresh id = %q, want %q", call.id, tc.stored.ID)
				}
				// Both fields must carry real values, never a nil that could erase data.
				assertStringPtr(t, call.email, tc.wantEmail)
				assertStringPtr(t, call.displayName, tc.wantName)
			}
		})
	}
}

func TestProvision_ProvisionError(t *testing.T) {
	dbErr := errors.New("connection refused")
	repo := &fakeUserRepo{provisionErr: dbErr}
	p := NewUserProvisioner(repo)

	got, err := p.Provision(context.Background(), IdentityClaims{Subject: "s1", Email: strPtr("a@x.com")})
	if !errors.Is(err, dbErr) {
		t.Fatalf("error = %v, want wrapping %v", err, dbErr)
	}
	if got != (User{}) {
		t.Fatalf("user = %+v, want zero value on error", got)
	}
	if len(repo.refreshCalls) != 0 {
		t.Fatalf("refresh calls = %d, want 0 after provision failure", len(repo.refreshCalls))
	}
}

func TestProvision_RefreshError(t *testing.T) {
	dbErr := errors.New("connection reset")
	repo := &fakeUserRepo{
		stored:     User{ID: "u1", Email: strPtr("old@x.com"), Role: RoleLearner},
		refreshErr: dbErr,
	}
	p := NewUserProvisioner(repo)

	got, err := p.Provision(context.Background(), IdentityClaims{Subject: "s1", Email: strPtr("new@x.com")})
	if !errors.Is(err, dbErr) {
		t.Fatalf("error = %v, want wrapping %v", err, dbErr)
	}
	if got != (User{}) {
		t.Fatalf("user = %+v, want zero value on error", got)
	}
}
