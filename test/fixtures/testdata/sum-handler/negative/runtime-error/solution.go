package sumhandler

import (
	"encoding/json"
	"net/http"
	"strconv"
)

// NewHandler panics when a parameter is missing.
func NewHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a, _ := strconv.Atoi(r.URL.Query()["a"][0])
		b, _ := strconv.Atoi(r.URL.Query()["b"][0])
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]int{"sum": a + b})
	})
}
