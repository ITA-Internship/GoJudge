package userbridge

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	coreuser "github.com/ITA-Internship/GoJudge/internal/core/user"
	domainuser "github.com/ITA-Internship/GoJudge/internal/domain/user"
)

type refreshCall struct {
	id          uuid.UUID
	email       *string
	displayName *string
}

// fakeRepo is a domainuser.Repository that returns preset values and records calls.
type fakeRepo struct {
	provisioned domainuser.User
	err         error

	gotInput     domainuser.ProvisionInput
	refreshCalls []refreshCall
}

func (f *fakeRepo) ProvisionUser(_ context.Context, in domainuser.ProvisionInput) (domainuser.User, error) {
	f.gotInput = in
	return f.provisioned, f.err
}

func (f *fakeRepo) RefreshProfile(_ context.Context, id uuid.UUID, email, displayName *string) error {
	f.refreshCalls = append(f.refreshCalls, refreshCall{id: id, email: email, displayName: displayName})
	return f.err
}

func (f *fakeRepo) GetUserByID(context.Context, uuid.UUID) (domainuser.User, error) {
	return domainuser.User{}, errors.New("not used by the bridge")
}

func strPtr(s string) *string { return &s }

func TestBridge_ProvisionUser(t *testing.T) {
	id := uuid.New()
	// Every field is set so a field that is forgotten in the mapping fails the test.
	repo := &fakeRepo{provisioned: domainuser.User{
		ID:          id,
		Email:       strPtr("a@x.com"),
		DisplayName: strPtr("A"),
		Role:        "administrator",
	}}
	b := New(repo)

	got, err := b.ProvisionUser(context.Background(), "auth0|1", strPtr("claim@x.com"), strPtr("Claim"))
	if err != nil {
		t.Fatalf("ProvisionUser() error = %v", err)
	}

	if repo.gotInput.AuthSubject != "auth0|1" ||
		repo.gotInput.Email == nil || *repo.gotInput.Email != "claim@x.com" ||
		repo.gotInput.DisplayName == nil || *repo.gotInput.DisplayName != "Claim" {
		t.Fatalf("repo input = %+v, want subject, email and display name forwarded", repo.gotInput)
	}

	if got.ID != id.String() {
		t.Fatalf("ID = %q, want %q", got.ID, id.String())
	}
	if got.Role != coreuser.RoleAdministrator {
		t.Fatalf("Role = %q, want %q", got.Role, coreuser.RoleAdministrator)
	}
	if got.Email == nil || *got.Email != "a@x.com" {
		t.Fatalf("Email = %v, want a@x.com", got.Email)
	}
	if got.DisplayName == nil || *got.DisplayName != "A" {
		t.Fatalf("DisplayName = %v, want A", got.DisplayName)
	}
}

func TestBridge_ProvisionUser_Error(t *testing.T) {
	dbErr := errors.New("connection refused")
	b := New(&fakeRepo{err: dbErr})

	got, err := b.ProvisionUser(context.Background(), "auth0|1", nil, nil)
	if !errors.Is(err, dbErr) {
		t.Fatalf("error = %v, want %v", err, dbErr)
	}
	if got != (coreuser.User{}) {
		t.Fatalf("user = %+v, want zero value on error", got)
	}
}

func TestBridge_RefreshProfile(t *testing.T) {
	id := uuid.New()
	repo := &fakeRepo{}
	b := New(repo)

	if err := b.RefreshProfile(context.Background(), id.String(), strPtr("a@x.com"), strPtr("A")); err != nil {
		t.Fatalf("RefreshProfile() error = %v", err)
	}

	if len(repo.refreshCalls) != 1 {
		t.Fatalf("refresh calls = %d, want 1", len(repo.refreshCalls))
	}
	call := repo.refreshCalls[0]
	if call.id != id {
		t.Fatalf("id = %v, want %v", call.id, id)
	}
	if call.email == nil || *call.email != "a@x.com" || call.displayName == nil || *call.displayName != "A" {
		t.Fatalf("call = %+v, want email and display name forwarded", call)
	}
}

func TestBridge_RefreshProfile_InvalidID(t *testing.T) {
	repo := &fakeRepo{}
	b := New(repo)

	err := b.RefreshProfile(context.Background(), "not-a-uuid", strPtr("a@x.com"), nil)
	if err == nil {
		t.Fatal("RefreshProfile() error = nil, want error for an invalid id")
	}
	if len(repo.refreshCalls) != 0 {
		t.Fatalf("refresh calls = %d, want 0 for an invalid id", len(repo.refreshCalls))
	}
}

func TestBridge_RefreshProfile_Error(t *testing.T) {
	dbErr := errors.New("connection reset")
	b := New(&fakeRepo{err: dbErr})

	err := b.RefreshProfile(context.Background(), uuid.NewString(), strPtr("a@x.com"), nil)
	if !errors.Is(err, dbErr) {
		t.Fatalf("error = %v, want %v", err, dbErr)
	}
}
