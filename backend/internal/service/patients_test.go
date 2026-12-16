package service

import (
	"context"
	"errors"
	"testing"

	"clinic-modernization/backend/internal/domain"
	"clinic-modernization/backend/internal/repository/memory"
	"clinic-modernization/backend/internal/validation"
)

func TestListPatientsPagination(t *testing.T) {
	svc := NewPatientService(memory.NewFixtureStore()) // 30 patients
	cases := []struct {
		page, size, wantItems, wantPages int
		wantFirstID                      int64
	}{
		{1, 25, 25, 2, 1},
		{2, 25, 5, 2, 26},
		{3, 10, 10, 3, 21},
		{4, 10, 0, 3, 0}, // past the end: empty, not an error
	}
	for _, c := range cases {
		got, err := svc.ListPatients(context.Background(), validation.Pagination{Page: c.page, PageSize: c.size})
		if err != nil {
			t.Fatalf("page %d: %v", c.page, err)
		}
		if len(got.Items) != c.wantItems || got.TotalPages != c.wantPages || got.TotalItems != 30 {
			t.Errorf("page %d size %d: items=%d pages=%d total=%d", c.page, c.size, len(got.Items), got.TotalPages, got.TotalItems)
		}
		if c.wantItems > 0 && got.Items[0].ID != c.wantFirstID {
			t.Errorf("page %d: first id %d, want %d", c.page, got.Items[0].ID, c.wantFirstID)
		}
		if got.Items == nil {
			t.Errorf("page %d: Items must be an empty slice, not nil", c.page)
		}
	}
}

func TestNotFoundForUnknownPatient(t *testing.T) {
	svc := NewPatientService(memory.NewFixtureStore())
	ctx := context.Background()
	if _, err := svc.GetPatient(ctx, 9999); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("GetPatient: %v", err)
	}
	if _, err := svc.GetCharts(ctx, 9999); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("GetCharts: %v", err)
	}
	if _, err := svc.GetVisits(ctx, 9999); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("GetVisits: %v", err)
	}
}

func TestPatientWithoutVisitsReturnsEmptyList(t *testing.T) {
	svc := NewPatientService(memory.NewFixtureStore())
	v, err := svc.GetVisits(context.Background(), memory.FixtureNoVisitsID)
	if err != nil || v == nil || len(v) != 0 {
		t.Fatalf("got %v, %v; want empty non-nil slice", v, err)
	}
}

func TestRepositoryErrorsPropagate(t *testing.T) {
	store := memory.NewFixtureStore()
	boom := errors.New("connection refused")
	store.Err = boom
	svc := NewPatientService(store)
	ctx := context.Background()
	calls := map[string]func() error{
		"list": func() error {
			_, err := svc.ListPatients(ctx, validation.Pagination{Page: 1, PageSize: 10})
			return err
		},
		"get":     func() error { _, err := svc.GetPatient(ctx, 1); return err },
		"charts":  func() error { _, err := svc.GetCharts(ctx, 1); return err },
		"visits":  func() error { _, err := svc.GetVisits(ctx, 1); return err },
		"summary": func() error { _, err := svc.GetSummary(ctx); return err },
	}
	for name, call := range calls {
		if err := call(); !errors.Is(err, boom) {
			t.Errorf("%s: error %v should wrap the repository error", name, err)
		}
	}
}
