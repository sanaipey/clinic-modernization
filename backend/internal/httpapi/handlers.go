// Package httpapi exposes the read-only REST API. Handlers only parse input,
// call the service, and shape JSON; business rules live in package service.
package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"clinic-modernization/backend/internal/repository"
	"clinic-modernization/backend/internal/service"
	"clinic-modernization/backend/internal/validation"
)

// Deps are the handler dependencies.
type Deps struct {
	Service        *service.PatientService
	Ready          repository.Pinger
	Logger         *slog.Logger
	RequestTimeout time.Duration
	Version        string
}

type api struct {
	svc     *service.PatientService
	ready   repository.Pinger
	log     *slog.Logger
	version string
}

// NewHandler builds the full HTTP handler, including middleware.
//
// Middleware order (outermost first): recover -> request ID -> timeout ->
// logging -> security headers -> router. Logging sits inside the context
// wrappers so it sees the same *http.Request the router annotates with r.Pattern.
func NewHandler(d Deps) http.Handler {
	a := &api{svc: d.Service, ready: d.Ready, log: d.Logger, version: d.Version}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", a.health)
	mux.HandleFunc("GET /ready", a.readiness)
	mux.HandleFunc("GET /api/v1/summary", a.summary)
	mux.HandleFunc("GET /api/v1/patients", a.listPatients)
	mux.HandleFunc("GET /api/v1/patients/{id}", a.getPatient)
	mux.HandleFunc("GET /api/v1/patients/{id}/charts", a.getCharts)
	mux.HandleFunc("GET /api/v1/patients/{id}/visits", a.getVisits)
	mux.HandleFunc("/", a.fallback)

	var h http.Handler = mux
	h = withSecurityHeaders(h)
	h = withLogging(d.Logger, h)
	h = withTimeout(d.RequestTimeout, h)
	h = withRequestID(h)
	h = withRecover(d.Logger, h)
	return h
}

// health is liveness: the process is up and serving HTTP. It deliberately
// does not touch the database, so a DB outage does not cause restarts.
func (a *api) health(w http.ResponseWriter, r *http.Request) {
	writeData(w, http.StatusOK, map[string]string{"status": "ok", "version": a.version}, nil)
}

// readiness reports whether the API can serve data (database reachable).
func (a *api) readiness(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := a.ready.Ping(ctx); err != nil {
		a.log.WarnContext(r.Context(), "readiness check failed", "request_id", requestIDFrom(r.Context()), "error", err.Error())
		writeError(w, r, http.StatusServiceUnavailable, "not_ready", "database is not reachable")
		return
	}
	writeData(w, http.StatusOK, map[string]any{"status": "ready", "checks": map[string]string{"database": "ok"}}, nil)
}

func (a *api) summary(w http.ResponseWriter, r *http.Request) {
	sum, err := a.svc.GetSummary(r.Context())
	if err != nil {
		a.handleError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, sum, nil)
}

type pageMeta struct {
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	TotalItems int64 `json:"total_items"`
	TotalPages int   `json:"total_pages"`
}

func (a *api) listPatients(w http.ResponseWriter, r *http.Request) {
	p, err := validation.ParsePagination(r.URL.Query())
	if err != nil {
		a.handleError(w, r, err)
		return
	}
	page, err := a.svc.ListPatients(r.Context(), p)
	if err != nil {
		a.handleError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, page.Items, pageMeta{
		Page: page.Page, PageSize: page.PageSize, TotalItems: page.TotalItems, TotalPages: page.TotalPages,
	})
}

func (a *api) getPatient(w http.ResponseWriter, r *http.Request) {
	id, err := validation.ParseID(r.PathValue("id"))
	if err != nil {
		a.handleError(w, r, err)
		return
	}
	p, err := a.svc.GetPatient(r.Context(), id)
	if err != nil {
		a.handleError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, p, nil)
}

func (a *api) getCharts(w http.ResponseWriter, r *http.Request) {
	id, err := validation.ParseID(r.PathValue("id"))
	if err != nil {
		a.handleError(w, r, err)
		return
	}
	charts, err := a.svc.GetCharts(r.Context(), id)
	if err != nil {
		a.handleError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, charts, nil)
}

func (a *api) getVisits(w http.ResponseWriter, r *http.Request) {
	id, err := validation.ParseID(r.PathValue("id"))
	if err != nil {
		a.handleError(w, r, err)
		return
	}
	visits, err := a.svc.GetVisits(r.Context(), id)
	if err != nil {
		a.handleError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, visits, nil)
}

// fallback handles unknown routes and non-GET methods. The API is read-only
// in this phase, so any write method gets 405.
func (a *api) fallback(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		writeError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "this API is read-only")
		return
	}
	writeError(w, r, http.StatusNotFound, "route_not_found", "no such endpoint")
}
