package postgres

import (
	"context"
	"errors"
	"io"
	"net"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/puddle/v2"
)

// SQLSTATE values and classes used to classify errors
// (https://www.postgresql.org/docs/current/errcodes-appendix.html).
const (
	sqlStateCheckViolation  = "23514"
	sqlStateUniqueViolation = "23505"

	sqlClassConnectionException   = "08"
	sqlClassInsufficientResources = "53"
	sqlClassOperatorIntervention  = "57"
	sqlStateQueryCanceled         = "57014" // statement_timeout or a cancel request
)

// isUnavailable reports whether err means that the database could not answer:
// the pool is closed, the connection failed or broke, the deadline was
// exceeded, or the server refused work for lack of resources or because it is
// shutting down. A cancelled context (the caller went away) is not
// unavailability.
func isUnavailable(err error) bool {
	if err == nil || errors.Is(err, context.Canceled) {
		return false
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch {
		case pgErr.Code == sqlStateQueryCanceled:
			return true
		case strings.HasPrefix(pgErr.Code, sqlClassConnectionException),
			strings.HasPrefix(pgErr.Code, sqlClassInsufficientResources),
			strings.HasPrefix(pgErr.Code, sqlClassOperatorIntervention):
			return true
		default:
			return false
		}
	}

	var connectErr *pgconn.ConnectError
	var netErr net.Error
	return errors.Is(err, context.DeadlineExceeded) ||
		errors.Is(err, puddle.ErrClosedPool) ||
		errors.Is(err, io.EOF) ||
		errors.Is(err, io.ErrUnexpectedEOF) ||
		errors.As(err, &connectErr) ||
		errors.As(err, &netErr) ||
		pgconn.Timeout(err)
}

// isCheckViolation reports whether err is a CHECK constraint violation.
func isCheckViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == sqlStateCheckViolation
}


// isUniqueViolation reports whether err violates the named unique constraint
// or unique index.
func isUniqueViolation(err error, constraint string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) &&
		pgErr.Code == sqlStateUniqueViolation &&
		pgErr.ConstraintName == constraint
}
