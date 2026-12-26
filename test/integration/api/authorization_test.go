//go:build integration

package api_test

import "testing"

// PostgreSQL is authoritative for roles (#86 AC-04): on the running server, a
// promotion and a demotion in the users table both apply to the next request
// with the same token.
func TestAuthorization_RoleChangeAppliesToNextRequest(t *testing.T) {
	api := newTestAPI(t)
	token := api.idp.token(t, "auth0|alice", nil)
	id := getMe(t, api.url, token).ID

	for _, role := range []string{"administrator", "learner"} {
		if _, err := api.pool.Exec(t.Context(),
			"UPDATE users SET role = $1 WHERE id = $2", role, id); err != nil {
			t.Fatalf("set role %s: %v", role, err)
		}

		if got := getMe(t, api.url, token).Role; got != role {
			t.Errorf("role after database change = %q, want %q", got, role)
		}
	}
}
