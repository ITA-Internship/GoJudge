package sumhandler

import "net/http"

// NewHandler returns a function where an http.Handler is required.
func NewHandler() http.Handler {
	return func(w http.ResponseWriter, r *http.Request) {}
}
