// Package logging builds the structured (JSON) application logger.
//
// Privacy rule for the whole codebase: log identifiers of *requests*
// (request ID, route pattern, status, latency), never patient names,
// phone numbers, national ID references or full records.
package logging

import (
	"io"
	"log/slog"
)

// New returns a JSON slog.Logger at the given level ("debug", "info", "warn", "error").
func New(level string, w io.Writer) *slog.Logger {
	var lvl slog.Level
	if err := lvl.UnmarshalText([]byte(level)); err != nil {
		lvl = slog.LevelInfo
	}
	h := slog.NewJSONHandler(w, &slog.HandlerOptions{Level: lvl})
	return slog.New(h).With("service", "workbench-api")
}
