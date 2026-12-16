package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"clinic-modernization/backend/internal/domain"
	"clinic-modernization/backend/internal/validation"
)

// Every response uses one of two envelopes:
//
//	success: {"data": ..., "meta": {...}}            (meta optional)
//	error:   {"error": {"code": "...", "message": "...", "request_id": "..."}}

type envelope struct {
	Data any `json:"data"`
	Meta any `json:"meta,omitempty"`
}

type apiError struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"request_id,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeData(w http.ResponseWriter, status int, data, meta any) {
	writeJSON(w, status, envelope{Data: data, Meta: meta})
}

func writeError(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	writeJSON(w, status, map[string]apiError{
		"error": {Code: code, Message: message, RequestID: requestIDFrom(r.Context())},
	})
}

// handleError maps service errors to HTTP responses. Internal error details
// are logged (without patient data) but never returned to the client.
func (a *api) handleError(w http.ResponseWriter, r *http.Request, err error) {
	var ve *validation.Error
	switch {
	case errors.As(err, &ve):
		writeError(w, r, http.StatusBadRequest, "invalid_request", ve.Error())
	case errors.Is(err, domain.ErrNotFound):
		writeError(w, r, http.StatusNotFound, "not_found", "the requested record was not found")
	case errors.Is(err, context.DeadlineExceeded):
		a.log.WarnContext(r.Context(), "request timed out", "request_id", requestIDFrom(r.Context()), "pattern", r.Pattern)
		writeError(w, r, http.StatusServiceUnavailable, "timeout", "the request timed out; please retry")
	case errors.Is(err, context.Canceled):
		// Client went away; nothing useful to send.
		writeError(w, r, 499, "client_closed_request", "request cancelled")
	default:
		a.log.ErrorContext(r.Context(), "request failed",
			slog.String("request_id", requestIDFrom(r.Context())), slog.String("pattern", r.Pattern), slog.String("error", err.Error()))
		writeError(w, r, http.StatusInternalServerError, "internal_error", "an internal error occurred")
	}
}
