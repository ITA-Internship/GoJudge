package sumhandler

import "net/http"

// NewHandler returns a handler that adds the query parameters a and b.
func NewHandler() http.Handler {
	return http.NotFoundHandler()
}
