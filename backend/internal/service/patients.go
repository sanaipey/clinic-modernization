// Package service contains application logic between HTTP handlers and
// repositories: pagination math, "does the patient exist?" rules, and
// consistent error semantics. It knows nothing about HTTP or SQL.
package service

import (
	"context"
	"fmt"

	"clinic-modernization/backend/internal/domain"
	"clinic-modernization/backend/internal/repository"
	"clinic-modernization/backend/internal/validation"
)

// PatientService implements the read-only patient and chart use cases.
type PatientService struct {
	store repository.Store
}

// NewPatientService builds the service.
func NewPatientService(store repository.Store) *PatientService {
	return &PatientService{store: store}
}

// Page is one page of patient summaries plus pagination metadata.
type Page struct {
	Items      []domain.PatientSummary
	Page       int
	PageSize   int
	TotalItems int64
	TotalPages int
}

// ListPatients returns a page of patients. Requests past the last page return
// an empty Items slice (not an error), with accurate totals.
func (s *PatientService) ListPatients(ctx context.Context, p validation.Pagination) (Page, error) {
	total, err := s.store.CountPatients(ctx)
	if err != nil {
		return Page{}, fmt.Errorf("list patients: %w", err)
	}
	items := []domain.PatientSummary{}
	if int64(p.Offset()) < total {
		items, err = s.store.ListPatients(ctx, p.PageSize, p.Offset())
		if err != nil {
			return Page{}, fmt.Errorf("list patients: %w", err)
		}
	}
	return Page{
		Items: items, Page: p.Page, PageSize: p.PageSize, TotalItems: total,
		TotalPages: int((total + int64(p.PageSize) - 1) / int64(p.PageSize)),
	}, nil
}

// GetPatient returns domain.ErrNotFound for an unknown ID.
func (s *PatientService) GetPatient(ctx context.Context, id int64) (domain.Patient, error) {
	p, err := s.store.GetPatient(ctx, id)
	if err != nil {
		return domain.Patient{}, fmt.Errorf("get patient: %w", err)
	}
	if p.HistoricalIdentifiers == nil {
		p.HistoricalIdentifiers = []domain.HistoricalIdentifier{}
	}
	return p, nil
}

// GetCharts returns the patient's charts with volumes and locations.
// An unknown patient is ErrNotFound; a known patient with no charts is an empty list.
func (s *PatientService) GetCharts(ctx context.Context, patientID int64) ([]domain.Chart, error) {
	if err := s.requirePatient(ctx, patientID); err != nil {
		return nil, err
	}
	charts, err := s.store.ListChartsByPatient(ctx, patientID)
	if err != nil {
		return nil, fmt.Errorf("get charts: %w", err)
	}
	if charts == nil {
		charts = []domain.Chart{}
	}
	return charts, nil
}

// GetVisits returns visit history newest first. Unknown patient => ErrNotFound;
// a patient without visits => empty list.
func (s *PatientService) GetVisits(ctx context.Context, patientID int64) ([]domain.Visit, error) {
	if err := s.requirePatient(ctx, patientID); err != nil {
		return nil, err
	}
	visits, err := s.store.ListVisitsByPatient(ctx, patientID)
	if err != nil {
		return nil, fmt.Errorf("get visits: %w", err)
	}
	if visits == nil {
		visits = []domain.Visit{}
	}
	return visits, nil
}

// GetSummary returns dashboard counts.
func (s *PatientService) GetSummary(ctx context.Context) (domain.Summary, error) {
	sum, err := s.store.GetSummary(ctx)
	if err != nil {
		return domain.Summary{}, fmt.Errorf("get summary: %w", err)
	}
	return sum, nil
}

func (s *PatientService) requirePatient(ctx context.Context, id int64) error {
	ok, err := s.store.PatientExists(ctx, id)
	if err != nil {
		return fmt.Errorf("check patient: %w", err)
	}
	if !ok {
		return domain.ErrNotFound
	}
	return nil
}
