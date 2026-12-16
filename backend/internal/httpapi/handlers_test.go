package httpapi

// Unit tests: real handlers + real service + in-memory fake repository.
// They verify HTTP behaviour, not SQL (see repository/mysql integration tests).

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"clinic-modernization/backend/internal/logging"
	"clinic-modernization/backend/internal/repository/memory"
	"clinic-modernization/backend/internal/service"
)

type testServer struct {
	handler http.Handler
	store   *memory.Store
	logs    *bytes.Buffer
}

func newTestServer(t *testing.T) *testServer {
	t.Helper()
	store := memory.NewFixtureStore()
	logs := &bytes.Buffer{}
	h := NewHandler(Deps{
		Service:        service.NewPatientService(store),
		Ready:          store,
		Logger:         logging.New("debug", logs),
		RequestTimeout: 200 * time.Millisecond,
		Version:        "test",
	})
	return &testServer{handler: h, store: store, logs: logs}
}

type response struct {
	Status int
	Header http.Header
	Data   json.RawMessage `json:"data"`
	Meta   json.RawMessage `json:"meta"`
	Error  *apiError       `json:"error"`
}

func (s *testServer) do(t *testing.T, method, path string) response {
	t.Helper()
	rec := httptest.NewRecorder()
	s.handler.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	var r response
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatalf("%s %s: response is not JSON: %v\n%s", method, path, err, rec.Body.String())
	}
	r.Status, r.Header = rec.Code, rec.Header()
	return r
}

func decode[T any](t *testing.T, raw json.RawMessage) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("decode %s: %v", raw, err)
	}
	return v
}

func expectError(t *testing.T, r response, status int, code string) {
	t.Helper()
	if r.Status != status || r.Error == nil || r.Error.Code != code {
		t.Fatalf("got status %d error %+v; want %d %q", r.Status, r.Error, status, code)
	}
	if r.Error.RequestID == "" {
		t.Error("error response should include request_id")
	}
}

func TestHealth(t *testing.T) {
	s := newTestServer(t)
	r := s.do(t, "GET", "/health")
	if r.Status != 200 || decode[map[string]string](t, r.Data)["status"] != "ok" {
		t.Fatalf("health: %d %s", r.Status, r.Data)
	}
	// Liveness must not depend on the database.
	s.store.Err = errors.New("db down")
	if r := s.do(t, "GET", "/health"); r.Status != 200 {
		t.Fatalf("health should stay 200 when DB is down, got %d", r.Status)
	}
}

func TestReadiness(t *testing.T) {
	s := newTestServer(t)
	if r := s.do(t, "GET", "/ready"); r.Status != 200 {
		t.Fatalf("ready: %d", r.Status)
	}
	s.store.Err = errors.New("dial tcp: connection refused")
	r := s.do(t, "GET", "/ready")
	expectError(t, r, 503, "not_ready")
}

func TestListPatientsDefaultPagination(t *testing.T) {
	s := newTestServer(t)
	r := s.do(t, "GET", "/api/v1/patients")
	if r.Status != 200 {
		t.Fatalf("status %d", r.Status)
	}
	items := decode[[]map[string]any](t, r.Data)
	meta := decode[pageMeta](t, r.Meta)
	if len(items) != 25 || meta != (pageMeta{Page: 1, PageSize: 25, TotalItems: 30, TotalPages: 2}) {
		t.Fatalf("items=%d meta=%+v", len(items), meta)
	}
	first := items[0]
	if first["legacy_patient_id"] != "LEG-P-000101" || first["active_chart_number"] != "CH-000101" {
		t.Errorf("first item missing identifiers: %v", first)
	}
	// The list view is a summary: no contact or national ID data.
	for _, field := range []string{"phone_number", "national_id_ref"} {
		if _, ok := first[field]; ok {
			t.Errorf("list item should not include %s", field)
		}
	}
}

func TestListPatientsCustomPage(t *testing.T) {
	s := newTestServer(t)
	r := s.do(t, "GET", "/api/v1/patients?page=3&page_size=10")
	items := decode[[]map[string]any](t, r.Data)
	if r.Status != 200 || len(items) != 10 || items[0]["id"].(float64) != 21 {
		t.Fatalf("status=%d len=%d", r.Status, len(items))
	}
	r = s.do(t, "GET", "/api/v1/patients?page=99&page_size=10")
	if r.Status != 200 || string(r.Data) != "[]" {
		t.Fatalf("past last page should be 200 with [], got %d %s", r.Status, r.Data)
	}
}

func TestListPatientsInvalidPagination(t *testing.T) {
	s := newTestServer(t)
	for _, q := range []string{"page=0", "page=-2", "page=abc", "page_size=0", "page_size=101", "page=1&page=2"} {
		t.Run(q, func(t *testing.T) {
			expectError(t, s.do(t, "GET", "/api/v1/patients?"+q), 400, "invalid_request")
		})
	}
}

func TestGetPatient(t *testing.T) {
	s := newTestServer(t)
	r := s.do(t, "GET", "/api/v1/patients/2")
	if r.Status != 200 {
		t.Fatalf("status %d", r.Status)
	}
	p := decode[map[string]any](t, r.Data)
	if p["legacy_patient_id"] != "LEG-P-000202" {
		t.Errorf("legacy id = %v", p["legacy_patient_id"])
	}
	hist := p["historical_identifiers"].([]any)
	if len(hist) != 1 || hist[0].(map[string]any)["value"] != "OLD-P-00202" {
		t.Errorf("historical identifiers = %v", hist)
	}
}

func TestGetPatientDatesAndNulls(t *testing.T) {
	s := newTestServer(t)
	p := decode[map[string]any](t, s.do(t, "GET", "/api/v1/patients/1").Data)
	if p["date_of_birth"] != "1990-05-17" || p["last_visit_date"] != "2026-10-01" {
		t.Errorf("dates: dob=%v last=%v", p["date_of_birth"], p["last_visit_date"])
	}
	p3 := decode[map[string]any](t, s.do(t, "GET", "/api/v1/patients/3").Data)
	if p3["date_of_birth"] != nil || p3["phone_number"] != nil {
		t.Errorf("missing optional values should be null: %v", p3)
	}
	if h, ok := p3["historical_identifiers"].([]any); !ok || len(h) != 0 {
		t.Errorf("historical_identifiers should be [] not null: %v", p3["historical_identifiers"])
	}
}

func TestPatientNotFound(t *testing.T) {
	s := newTestServer(t)
	for _, path := range []string{"/api/v1/patients/9999", "/api/v1/patients/9999/charts", "/api/v1/patients/9999/visits"} {
		expectError(t, s.do(t, "GET", path), 404, "not_found")
	}
}

func TestInvalidPatientIDs(t *testing.T) {
	s := newTestServer(t)
	for _, id := range []string{"0", "-1", "abc", "1.5", "007", "99999999999999999999", "%20"} {
		for _, suffix := range []string{"", "/charts", "/visits"} {
			expectError(t, s.do(t, "GET", "/api/v1/patients/"+id+suffix), 400, "invalid_request")
		}
	}
}

func TestChartsSingleVolumeWithLocationPath(t *testing.T) {
	s := newTestServer(t)
	r := s.do(t, "GET", "/api/v1/patients/1/charts")
	charts := decode[[]struct {
		LegacyChartNumber string `json:"legacy_chart_number"`
		Volumes           []struct {
			VolumeNumber int `json:"volume_number"`
			Location     struct {
				DisplayPath string `json:"display_path"`
			} `json:"location"`
		} `json:"volumes"`
	}](t, r.Data)
	if len(charts) != 1 || charts[0].LegacyChartNumber != "CH-000101" || len(charts[0].Volumes) != 1 {
		t.Fatalf("charts = %+v", charts)
	}
	want := "Records Room A → Cabinet 2 → Shelf 4 → File 18"
	if got := charts[0].Volumes[0].Location.DisplayPath; got != want {
		t.Errorf("display path = %q, want %q", got, want)
	}
}

func TestChartsMultipleVolumesInDifferentRooms(t *testing.T) {
	s := newTestServer(t)
	charts := decode[[]struct {
		Volumes []struct {
			VolumeNumber int    `json:"volume_number"`
			Status       string `json:"status"`
			Location     struct {
				RecordsRoom string `json:"records_room"`
				UnitType    string `json:"unit_type"`
			} `json:"location"`
		} `json:"volumes"`
	}](t, s.do(t, "GET", "/api/v1/patients/2/charts").Data)
	vols := charts[0].Volumes
	if len(vols) != 3 {
		t.Fatalf("want 3 volumes, got %d", len(vols))
	}
	for i, v := range vols {
		if v.VolumeNumber != i+1 {
			t.Errorf("volumes out of order: %+v", vols)
		}
	}
	if vols[0].Location.RecordsRoom == vols[1].Location.RecordsRoom || vols[0].Location.UnitType != "drawer" {
		t.Errorf("expected volume 1 in the archive drawer and others elsewhere: %+v", vols)
	}
}

func TestVisits(t *testing.T) {
	s := newTestServer(t)
	visits := decode[[]map[string]any](t, s.do(t, "GET", "/api/v1/patients/1/visits").Data)
	if len(visits) != 2 || visits[0]["visit_date"] != "2026-10-01" {
		t.Fatalf("visits = %v", visits)
	}
	if visits[1]["provider"] != nil {
		t.Errorf("cancelled visit should have null provider")
	}
	r := s.do(t, "GET", "/api/v1/patients/3/visits")
	if r.Status != 200 || string(r.Data) != "[]" {
		t.Fatalf("patient without visits: want 200 [], got %d %s", r.Status, r.Data)
	}
}

func TestSummary(t *testing.T) {
	s := newTestServer(t)
	sum := decode[map[string]int](t, s.do(t, "GET", "/api/v1/summary").Data)
	want := map[string]int{"total_patients": 30, "total_charts": 3, "total_chart_volumes": 5, "patients_needing_review": 1}
	for k, v := range want {
		if sum[k] != v {
			t.Errorf("%s = %d, want %d", k, sum[k], v)
		}
	}
}

func TestRepositoryErrorIsGeneric500(t *testing.T) {
	s := newTestServer(t)
	s.store.Err = errors.New("Error 1045: Access denied for user 'workbench_app'")
	for _, path := range []string{"/api/v1/patients", "/api/v1/patients/1", "/api/v1/patients/1/charts", "/api/v1/patients/1/visits", "/api/v1/summary"} {
		r := s.do(t, "GET", path)
		expectError(t, r, 500, "internal_error")
		if strings.Contains(r.Error.Message, "Access denied") {
			t.Errorf("%s leaked internal error to client", path)
		}
	}
}

func TestRequestTimeout(t *testing.T) {
	s := newTestServer(t)
	s.store.Block = true
	start := time.Now()
	expectError(t, s.do(t, "GET", "/api/v1/patients/1"), 503, "timeout")
	if time.Since(start) > 2*time.Second {
		t.Error("timeout middleware did not bound the request")
	}
}

func TestReadOnlyAndUnknownRoutes(t *testing.T) {
	s := newTestServer(t)
	for _, m := range []string{"POST", "PUT", "PATCH", "DELETE"} {
		r := s.do(t, m, "/api/v1/patients/1")
		expectError(t, r, 405, "method_not_allowed")
		if r.Header.Get("Allow") != "GET, HEAD" {
			t.Errorf("%s: Allow header = %q", m, r.Header.Get("Allow"))
		}
	}
	expectError(t, s.do(t, "GET", "/api/v1/nope"), 404, "route_not_found")
	// Search is intentionally NOT implemented (reserved: Future Feature 1).
	expectError(t, s.do(t, "GET", "/api/v1/patients/search"), 400, "invalid_request")
}

func TestSecurityHeadersAndRequestID(t *testing.T) {
	s := newTestServer(t)
	r := s.do(t, "GET", "/api/v1/patients/1")
	for k, v := range map[string]string{"Cache-Control": "no-store", "X-Content-Type-Options": "nosniff", "Content-Type": "application/json; charset=utf-8"} {
		if r.Header.Get(k) != v {
			t.Errorf("%s = %q, want %q", k, r.Header.Get(k), v)
		}
	}
	if len(r.Header.Get("X-Request-ID")) != 16 {
		t.Errorf("X-Request-ID = %q", r.Header.Get("X-Request-ID"))
	}
}

// Logs must describe requests, never patient data.
func TestLogsExcludePatientData(t *testing.T) {
	s := newTestServer(t)
	s.do(t, "GET", "/api/v1/patients/1")
	s.do(t, "GET", "/api/v1/patients/1/charts")
	s.do(t, "GET", "/api/v1/patients?page=1")
	logs := s.logs.String()
	for _, secret := range []string{memory.FixturePatient1FirstName, memory.FixturePatient1LastName,
		memory.FixturePatient1Phone, memory.FixturePatient1NID, "LEG-P-000101", "CH-000101"} {
		if strings.Contains(logs, secret) {
			t.Errorf("logs contain patient data %q", secret)
		}
	}
	if !strings.Contains(logs, `"pattern":"GET /api/v1/patients/{id}"`) {
		t.Errorf("logs should record the route pattern; got:\n%s", logs)
	}
	var line map[string]any
	if err := json.Unmarshal([]byte(strings.SplitN(logs, "\n", 2)[0]), &line); err != nil || line["level"] != slog.LevelInfo.String() {
		t.Errorf("log lines should be JSON with level INFO: %v %v", err, line)
	}
}

func TestPanicRecovery(t *testing.T) {
	logs := &bytes.Buffer{}
	h := withRecover(logging.New("info", logs), http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") }))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 500 || !strings.Contains(rec.Body.String(), "internal_error") {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}
}
