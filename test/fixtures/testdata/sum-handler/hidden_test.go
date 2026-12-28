package sumhandler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHidden(t *testing.T) {
	cases := []struct {
		method string
		url    string
		status int
		sum    int
	}{
		{http.MethodGet, "/sum?a=-7&b=4", http.StatusOK, -3},
		{http.MethodGet, "/sum?a=0&b=0", http.StatusOK, 0},
		{http.MethodGet, "/sum?b=1000000000&a=1000000000", http.StatusOK, 2000000000},
		{http.MethodGet, "/sum?a=1", http.StatusBadRequest, 0},
		{http.MethodGet, "/sum", http.StatusBadRequest, 0},
		{http.MethodGet, "/sum?a=x&b=1", http.StatusBadRequest, 0},
		{http.MethodGet, "/sum?a=1&b=2.5", http.StatusBadRequest, 0},
		{http.MethodPost, "/sum?a=1&b=2", http.StatusMethodNotAllowed, 0},
		{http.MethodDelete, "/sum?a=1&b=2", http.StatusMethodNotAllowed, 0},
	}
	for _, c := range cases {
		rec := httptest.NewRecorder()
		NewHandler().ServeHTTP(rec, httptest.NewRequest(c.method, c.url, nil))

		if rec.Code != c.status {
			t.Errorf("%s %s: status = %d, want %d", c.method, c.url, rec.Code, c.status)
			continue
		}
		if c.status != http.StatusOK {
			continue
		}
		// A pointer tells a missing or null sum from a sum of 0.
		var body struct {
			Sum *int `json:"sum"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body.Sum == nil || *body.Sum != c.sum {
			t.Errorf("%s %s: body = %q, want sum %d", c.method, c.url, rec.Body, c.sum)
		}
	}
}
