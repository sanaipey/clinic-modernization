// Package memory is an in-memory repository.Store used by unit tests (a
// "fake"). It lets handler and service tests run in milliseconds without a
// database, and can simulate failures (Err) and slow queries (Block).
//
// Unit tests that use this package do NOT prove the SQL is correct; the
// database integration tests in repository/mysql do that.
package memory

import (
	"context"
	"slices"
	"sync"

	"clinic-modernization/backend/internal/domain"
	"clinic-modernization/backend/internal/repository"
)

// Store is a concurrency-safe in-memory repository.Store.
type Store struct {
	mu       sync.RWMutex
	patients []domain.Patient
	charts   map[int64][]domain.Chart
	visits   map[int64][]domain.Visit

	// Err, when non-nil, is returned by every method (simulated outage).
	Err error
	// Block, when true, makes every method wait until the context is done
	// (simulated slow query, used to test request timeouts).
	Block bool
}

var _ repository.Store = (*Store)(nil)

// New returns an empty store.
func New() *Store {
	return &Store{charts: map[int64][]domain.Chart{}, visits: map[int64][]domain.Visit{}}
}

// AddPatient adds a patient with its charts and visits.
func (s *Store) AddPatient(p domain.Patient, charts []domain.Chart, visits []domain.Visit) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.patients = append(s.patients, p)
	slices.SortFunc(s.patients, func(a, b domain.Patient) int { return int(a.ID - b.ID) })
	s.charts[p.ID] = charts
	s.visits[p.ID] = visits
}

func (s *Store) fail(ctx context.Context) error {
	if s.Block {
		<-ctx.Done()
		return ctx.Err()
	}
	if s.Err != nil {
		return s.Err
	}
	return ctx.Err()
}

func (s *Store) Ping(ctx context.Context) error { return s.fail(ctx) }

func (s *Store) ListPatients(ctx context.Context, limit, offset int) ([]domain.PatientSummary, error) {
	if err := s.fail(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []domain.PatientSummary{}
	for i := offset; i < len(s.patients) && len(out) < limit; i++ {
		out = append(out, s.patients[i].PatientSummary)
	}
	return out, nil
}

func (s *Store) CountPatients(ctx context.Context) (int64, error) {
	if err := s.fail(ctx); err != nil {
		return 0, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return int64(len(s.patients)), nil
}

func (s *Store) GetPatient(ctx context.Context, id int64) (domain.Patient, error) {
	if err := s.fail(ctx); err != nil {
		return domain.Patient{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, p := range s.patients {
		if p.ID == id {
			if p.HistoricalIdentifiers == nil {
				p.HistoricalIdentifiers = []domain.HistoricalIdentifier{}
			}
			return p, nil
		}
	}
	return domain.Patient{}, domain.ErrNotFound
}

func (s *Store) PatientExists(ctx context.Context, id int64) (bool, error) {
	_, err := s.GetPatient(ctx, id)
	if err == domain.ErrNotFound {
		return false, nil
	}
	return err == nil, err
}

func (s *Store) ListChartsByPatient(ctx context.Context, patientID int64) ([]domain.Chart, error) {
	if err := s.fail(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.Chart{}, s.charts[patientID]...), nil
}

func (s *Store) ListVisitsByPatient(ctx context.Context, patientID int64) ([]domain.Visit, error) {
	if err := s.fail(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.Visit{}, s.visits[patientID]...), nil
}

func (s *Store) GetSummary(ctx context.Context) (domain.Summary, error) {
	if err := s.fail(ctx); err != nil {
		return domain.Summary{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	sum := domain.Summary{TotalPatients: int64(len(s.patients))}
	for _, p := range s.patients {
		if p.Status == "needs_review" {
			sum.PatientsNeedingReview++
		}
		for _, c := range s.charts[p.ID] {
			sum.TotalCharts++
			sum.TotalChartVolumes += int64(len(c.Volumes))
		}
	}
	return sum, nil
}
