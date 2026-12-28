package sumhandler

import "net/http"

// NewHandler returns a handler that never responds.
func NewHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for {
		}
	})
}
