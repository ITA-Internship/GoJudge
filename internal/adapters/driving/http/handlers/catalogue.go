// Package handlers holds the HTTP handlers of the GoJudge API: the driving
// adapters that translate HTTP requests into calls of the application
// services (docs/architecture/http-server.md).
package handlers

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driving/http/pagetoken"
	"github.com/ITA-Internship/GoJudge/internal/application/catalogue"
	"github.com/ITA-Internship/GoJudge/internal/domain/problem"
	"github.com/ITA-Internship/GoJudge/internal/observability"
)

// CataloguePath is the route of the catalogue list (SPEC-F02 §7.1, OQ-01
// proposed default). The route is public (FR-07).
const CataloguePath = "/api/v1/problems"

// Query parameters of the catalogue (SPEC-F02 §7.1).
const (
	paramPageSize  = "page_size"
	paramPageToken = "page_token"
	paramQuery     = "q"
)

// Response header values of a successful catalogue response (FR-14). The
// response holds no learner-specific data until F02-04, so shared caches
// may keep it for 30 seconds, the freshness limit of FR-15.
const (
	catalogueCacheControl = "public, max-age=30"
	errorCacheControl     = "no-store"
)

// SolvedState values of a catalogue entry (FR-05). Until F02-04 every entry
// is solvedUnknown.
const solvedUnknown = "unknown"

// tokenPurpose binds catalogue page tokens to this endpoint and this cursor
// format. A token of another endpoint, or of a later cursor format with
// another purpose, is rejected.
const tokenPurpose = "catalogue/v1"

// Error codes and messages of the catalogue (SPEC-F02 §7.1).
//
// TODO(F01-01): use the shared httperr package once PR #80 is merged, so the
// error envelope is written in one place.
const (
	codeValidationError    = "validation_error"
	codeInternalError      = "internal_error"
	codeServiceUnavailable = "service_unavailable"

	messageInternalError      = "Internal server error."
	messageServiceUnavailable = "Problem catalogue unavailable."
)

// CatalogueLister is the application service the handler calls:
// catalogue.Service in production, a stub in tests.
type CatalogueLister interface {
	ListPublished(ctx context.Context, req catalogue.PageRequest) (catalogue.Page, error)
}

// CatalogueHandler serves GET /api/v1/problems, the public problem
// catalogue (F02-02, SPEC-F02 FR-01 to FR-14). It validates the query,
// opens and seals page tokens, calls the catalogue service and maps its
// errors to the agreed status codes.
type CatalogueHandler struct {
	lister CatalogueLister
	tokens *pagetoken.Codec
	logger *slog.Logger
}

// NewCatalogueHandler returns a CatalogueHandler. It panics on a nil
// argument, because that is a wiring bug, not a runtime condition.
func NewCatalogueHandler(lister CatalogueLister, tokens *pagetoken.Codec, logger *slog.Logger) *CatalogueHandler {
	if lister == nil || tokens == nil || logger == nil {
		panic("handlers: NewCatalogueHandler: nil argument")
	}
	return &CatalogueHandler{lister: lister, tokens: tokens, logger: logger}
}

type catalogueResponse struct {
	Problems      []catalogueEntry `json:"problems"`
	NextPageToken string           `json:"next_page_token"`
}

// catalogueEntry has exactly the FR-03 fields and nothing else (FR-06).
type catalogueEntry struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Difficulty  int32  `json:"difficulty"`
	SolvedState string `json:"solved_state"`
}

// ServeHTTP implements the catalogue list.
func (h *CatalogueHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	limit, ok := parsePageSize(query.Get(paramPageSize))
	if !ok {
		writeValidationError(w, paramPageSize)
		return
	}

	search, err := problem.ParseTitleSearch(query.Get(paramQuery))
	if err != nil {
		writeValidationError(w, paramQuery)
		return
	}

	var after *problem.Cursor
	if raw := query.Get(paramPageToken); raw != "" {
		cursor, err := h.openToken(raw, search)
		if err != nil {
			writeValidationError(w, paramPageToken)
			return
		}
		after = &cursor
	}

	page, err := h.lister.ListPublished(r.Context(), catalogue.PageRequest{
		After:  after,
		Limit:  limit,
		Search: search,
	})
	if err != nil {
		h.writeListError(w, r, err)
		return
	}

	resp := catalogueResponse{
		Problems:      make([]catalogueEntry, 0, len(page.Problems)),
		NextPageToken: "",
	}
	for _, p := range page.Problems {
		resp.Problems = append(resp.Problems, catalogueEntry{
			ID:          p.ID.String(),
			Title:       p.Title,
			Difficulty:  p.Difficulty,
			SolvedState: solvedUnknown,
		})
	}
	if page.Next != nil {
		resp.NextPageToken = h.sealToken(*page.Next, search)
	}

	body, err := json.Marshal(resp)
	if err != nil {
		h.writeListError(w, r, err)
		return
	}
	body = append(body, '\n')

	// The ETag is a hash of the body (SPEC-F02 §6). Page tokens are
	// deterministic (package pagetoken), so the same page with the same
	// data always has the same body and the same ETag.
	etag := bodyETag(body)
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", catalogueCacheControl)
	if etagMatches(r.Header.Get("If-None-Match"), etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

// parsePageSize applies FR-09 and FR-10: unset or 0 is the default, values
// above the maximum are lowered to it, and a negative value or one that is
// not an integer is rejected. An integer too large for int is still an
// integer above the maximum, so it is lowered, not rejected.
func parsePageSize(raw string) (int, bool) {
	if raw == "" {
		return catalogue.DefaultPageSize, true
	}
	n, err := strconv.Atoi(raw)
	switch {
	case errors.Is(err, strconv.ErrRange) && !strings.HasPrefix(raw, "-"):
		return catalogue.MaxPageSize, true
	case err != nil, n < 0:
		return 0, false
	case n == 0:
		return catalogue.DefaultPageSize, true
	case n > catalogue.MaxPageSize:
		return catalogue.MaxPageSize, true
	default:
		return n, true
	}
}

// writeListError maps a service error to the FR-13 status codes. The error
// text goes to the log only; the client gets a generic message.
func (h *CatalogueHandler) writeListError(w http.ResponseWriter, r *http.Request, err error) {
	ctx := r.Context()
	attrs := []any{
		slog.String("path", r.URL.Path),
		slog.String("request_id", observability.RequestIDFromContext(ctx)),
		slog.String("error", err.Error()),
	}

	switch {
	case errors.Is(err, problem.ErrUnavailable):
		h.logger.WarnContext(ctx, "problem catalogue unavailable", attrs...)
		writeError(w, http.StatusServiceUnavailable, codeServiceUnavailable, messageServiceUnavailable)
	case errors.Is(err, context.Canceled):
		// The client went away or the server is shutting down: nobody
		// reads the answer, and it is not a server fault.
		h.logger.InfoContext(ctx, "problem catalogue request cancelled", attrs...)
		writeError(w, http.StatusServiceUnavailable, codeServiceUnavailable, messageServiceUnavailable)
	default:
		h.logger.ErrorContext(ctx, "problem catalogue request failed", attrs...)
		writeError(w, http.StatusInternalServerError, codeInternalError, messageInternalError)
	}
}

// Cursor payload layout, version 1 (bound to tokenPurpose):
//
//	difficulty  4 bytes, big-endian two's complement int32
//	id          16 bytes, the UUID
//	title       the rest, UTF-8
const cursorHeaderSize = 4 + 16

// maxCursorTitleBytes is the longest title a catalogue cursor may carry:
// MaxTitleLength characters of at most 4 bytes each.
const maxCursorTitleBytes = problem.MaxTitleLength * utf8.UTFMax

// sealToken encodes cursor into a page token bound to the search.
func (h *CatalogueHandler) sealToken(cursor problem.Cursor, search problem.TitleSearch) string {
	payload := make([]byte, cursorHeaderSize, cursorHeaderSize+len(cursor.Title))
	// #nosec G115 -- a bit-for-bit reinterpretation, reversed in openToken.
	binary.BigEndian.PutUint32(payload[0:4], uint32(cursor.Difficulty))
	copy(payload[4:cursorHeaderSize], cursor.ID[:])
	payload = append(payload, cursor.Title...)
	return h.tokens.Seal(tokenPurpose, search.Key(), payload)
}

// openToken decodes a page token issued by sealToken for the same search.
// Any other token is pagetoken.ErrInvalidToken (FR-10).
func (h *CatalogueHandler) openToken(token string, search problem.TitleSearch) (problem.Cursor, error) {
	payload, err := h.tokens.Open(tokenPurpose, search.Key(), token)
	if err != nil {
		return problem.Cursor{}, err
	}
	// The payload is authenticated, so only this server can have built it.
	// The checks below still guard against a format bug.
	if len(payload) < cursorHeaderSize || len(payload) > cursorHeaderSize+maxCursorTitleBytes {
		return problem.Cursor{}, pagetoken.ErrInvalidToken
	}
	title := payload[cursorHeaderSize:]
	if !utf8.Valid(title) {
		return problem.Cursor{}, pagetoken.ErrInvalidToken
	}
	id, err := uuid.FromBytes(payload[4:cursorHeaderSize])
	if err != nil {
		return problem.Cursor{}, pagetoken.ErrInvalidToken
	}
	return problem.Cursor{
		// #nosec G115 -- reverses the reinterpretation in sealToken.
		Difficulty: int32(binary.BigEndian.Uint32(payload[0:4])),
		Title:      string(title),
		ID:         id,
	}, nil
}

// bodyETag returns a strong entity tag for body: the first 128 bits of its
// SHA-256 hash, base64url-encoded.
func bodyETag(body []byte) string {
	sum := sha256.Sum256(body)
	return `"` + base64.RawURLEncoding.EncodeToString(sum[:16]) + `"`
}

// etagMatches reports whether an If-None-Match header value matches etag.
// It follows RFC 9110 §13.1.2: "*" matches any current representation, and
// entity tags in the list are compared with the weak comparison, so a
// W/ prefix is ignored.
func etagMatches(header, etag string) bool {
	if header == "" {
		return false
	}
	for candidate := range strings.SplitSeq(header, ",") {
		candidate = strings.TrimSpace(candidate)
		if candidate == "*" {
			return true
		}
		if strings.TrimPrefix(candidate, "W/") == etag {
			return true
		}
	}
	return false
}

// writeValidationError answers 400 validation_error for one query parameter
// (FR-10, FR-11). The message names the parameter, never its value.
func writeValidationError(w http.ResponseWriter, param string) {
	writeError(w, http.StatusBadRequest, codeValidationError, "Invalid query parameter: "+param+".")
}

type errorEnvelope struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// writeError writes the standard error envelope of CON-03
// ({"error":{"code","message"}}). Error responses are never cached.
func writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Del("ETag")
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", errorCacheControl)
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(errorEnvelope{Error: errorBody{Code: code, Message: message}})
}
