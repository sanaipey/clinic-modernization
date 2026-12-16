// Package validation parses and validates untrusted request input.
package validation

import (
	"fmt"
	"net/url"
	"strconv"
)

const (
	DefaultPage     = 1
	DefaultPageSize = 25
	MaxPageSize     = 100
	// MaxPage bounds OFFSET so a huge page number cannot force an expensive scan.
	MaxPage = 100000
)

// Error is a client input error; handlers map it to HTTP 400.
type Error struct {
	Field   string
	Message string
}

func (e *Error) Error() string { return e.Field + ": " + e.Message }

// ParseID parses a positive int64 path identifier. Only plain decimal digits
// are accepted ("42"); signs, spaces, exponents and leading zeros are rejected.
func ParseID(raw string) (int64, error) {
	invalid := &Error{Field: "id", Message: "must be a positive integer"}
	if raw == "" || len(raw) > 19 || raw[0] == '0' {
		return 0, invalid
	}
	for _, r := range raw {
		if r < '0' || r > '9' {
			return 0, invalid
		}
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id < 1 {
		return 0, invalid
	}
	return id, nil
}

// Pagination is a validated page request.
type Pagination struct {
	Page     int
	PageSize int
}

// Offset returns the SQL OFFSET for this page.
func (p Pagination) Offset() int { return (p.Page - 1) * p.PageSize }

// ParsePagination reads ?page= and ?page_size= (both optional).
func ParsePagination(q url.Values) (Pagination, error) {
	p := Pagination{Page: DefaultPage, PageSize: DefaultPageSize}
	var err error
	if p.Page, err = parseBoundedInt(q, "page", DefaultPage, 1, MaxPage); err != nil {
		return Pagination{}, err
	}
	if p.PageSize, err = parseBoundedInt(q, "page_size", DefaultPageSize, 1, MaxPageSize); err != nil {
		return Pagination{}, err
	}
	return p, nil
}

func parseBoundedInt(q url.Values, key string, def, lo, hi int) (int, error) {
	vals, ok := q[key]
	if !ok {
		return def, nil
	}
	msg := fmt.Sprintf("must be an integer between %d and %d", lo, hi)
	if len(vals) != 1 {
		return 0, &Error{Field: key, Message: "must be given once"}
	}
	n, err := strconv.Atoi(vals[0])
	if err != nil || n < lo || n > hi {
		return 0, &Error{Field: key, Message: msg}
	}
	return n, nil
}
