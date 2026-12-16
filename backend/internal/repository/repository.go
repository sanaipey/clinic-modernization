// Package repository defines the data-access contracts the services depend on.
//
// Services never see SQL. Implementations live in sub-packages:
//   - repository/mysql:  the synthetic legacy MySQL database (production path)
//   - repository/memory: in-memory fixtures for fast unit tests
//
// A future PostgreSQL staging store or Bahmni adapter can implement the same
// interfaces without changes to services or HTTP handlers.
package repository

import (
	"context"

	"clinic-modernization/backend/internal/domain"
)

// PatientRepository reads patient records.
type PatientRepository interface {
	// ListPatients returns one page of patients ordered by internal ID.
	ListPatients(ctx context.Context, limit, offset int) ([]domain.PatientSummary, error)
	CountPatients(ctx context.Context) (int64, error)
	// GetPatient returns domain.ErrNotFound if the patient does not exist.
	GetPatient(ctx context.Context, id int64) (domain.Patient, error)
	PatientExists(ctx context.Context, id int64) (bool, error)
}

// ChartRepository reads physical charts, volumes and their filing locations.
type ChartRepository interface {
	// ListChartsByPatient returns active charts first, then by ID; volumes by number.
	ListChartsByPatient(ctx context.Context, patientID int64) ([]domain.Chart, error)
}

// VisitRepository reads visit history.
type VisitRepository interface {
	// ListVisitsByPatient returns visits newest first.
	ListVisitsByPatient(ctx context.Context, patientID int64) ([]domain.Visit, error)
}

// SummaryRepository reads aggregate counts for the dashboard.
type SummaryRepository interface {
	GetSummary(ctx context.Context) (domain.Summary, error)
}

// Pinger reports whether the backing store is reachable (readiness).
type Pinger interface {
	Ping(ctx context.Context) error
}

// Store bundles every read capability the Workbench needs.
type Store interface {
	PatientRepository
	ChartRepository
	VisitRepository
	SummaryRepository
	Pinger
}
