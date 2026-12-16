package memory

import (
	"fmt"
	"time"

	"clinic-modernization/backend/internal/domain"
)

// Fixture patient IDs with known shapes, for tests.
const (
	FixtureSingleVolumeID = 1 // one chart, one volume, two visits, phone recorded
	FixtureMultiVolumeID  = 2 // three volumes in two rooms, historical identifier
	FixtureNoVisitsID     = 3 // no visits, no phone, needs review
	FixtureFillerCount    = 27
)

// Fixture names/identifiers, exported so tests can assert they never leak into logs.
const (
	FixturePatient1FirstName = "Zawadi"
	FixturePatient1LastName  = "Testfixture"
	FixturePatient1Phone     = "SYN-0700-111111"
	FixturePatient1NID       = "SYN-NID-0000001"
)

func ptr[T any](v T) *T { return &v }

func loc(id int64, room string, cabinet int, unitType string, unit, pos int) domain.ChartLocation {
	l := domain.ChartLocation{ID: id, RecordsRoom: room, Cabinet: cabinet, UnitType: unitType, UnitNumber: unit, FilePosition: pos}
	l.DisplayPath = l.Path()
	return l
}

// NewFixtureStore returns a store with 3 hand-written edge-case patients plus
// FixtureFillerCount simple patients (30 total), all synthetic.
func NewFixtureStore() *Store {
	s := New()
	created := time.Date(2015, 3, 2, 9, 30, 0, 0, time.UTC)
	doctor := &domain.ProviderRef{ID: 1, DisplayName: "Dr. Test Provider", ProviderType: "doctor", Specialty: ptr("General Practice")}

	s.AddPatient(domain.Patient{
		PatientSummary: domain.PatientSummary{
			ID: FixtureSingleVolumeID, LegacyPatientID: "LEG-P-000101", FirstName: FixturePatient1FirstName,
			LastName: FixturePatient1LastName, Sex: "female", DateOfBirth: domain.DatePtr(time.Date(1990, 5, 17, 0, 0, 0, 0, time.UTC)),
			Status: "active", RegistrationDate: domain.NewDate(created), ActiveChartNumber: ptr("CH-000101"),
		},
		PhoneNumber: ptr(FixturePatient1Phone), NationalIDRef: ptr(FixturePatient1NID),
		LastVisitDate: domain.DatePtr(time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)),
		CreatedAt:     created, UpdatedAt: created,
	}, []domain.Chart{{
		ID: 1, LegacyChartNumber: "CH-000101", Status: "active", CreatedAt: created,
		Volumes: []domain.ChartVolume{{ID: 1, VolumeNumber: 1, Status: "on_shelf", Location: loc(18, "Records Room A", 2, "shelf", 4, 18)}},
	}}, []domain.Visit{
		{ID: 2, VisitDate: domain.NewDate(time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)), Status: "completed", Provider: doctor},
		{ID: 1, VisitDate: domain.NewDate(time.Date(2024, 1, 9, 0, 0, 0, 0, time.UTC)), Status: "cancelled"},
	})

	s.AddPatient(domain.Patient{
		PatientSummary: domain.PatientSummary{
			ID: FixtureMultiVolumeID, LegacyPatientID: "LEG-P-000202", FirstName: "Baraka", LastName: "Fixturedata",
			Sex: "male", DateOfBirth: domain.DatePtr(time.Date(1961, 11, 2, 0, 0, 0, 0, time.UTC)),
			Status: "active", RegistrationDate: domain.NewDate(created), ActiveChartNumber: ptr("CH-000202"),
		},
		CreatedAt: created, UpdatedAt: created,
		HistoricalIdentifiers: []domain.HistoricalIdentifier{{
			Type: "legacy_patient_id", Value: "OLD-P-00202", Note: ptr("Re-registered under a new legacy patient ID"),
		}},
	}, []domain.Chart{{
		ID: 2, LegacyChartNumber: "CH-000202", Status: "active", CreatedAt: created,
		Volumes: []domain.ChartVolume{
			{ID: 2, VolumeNumber: 1, Status: "archived", Location: loc(1601, "Records Room C (Archive)", 1, "drawer", 1, 1)},
			{ID: 3, VolumeNumber: 2, Status: "on_shelf", Location: loc(40, "Records Room A", 1, "shelf", 1, 40)},
			{ID: 4, VolumeNumber: 3, Status: "checked_out", Location: loc(41, "Records Room A", 1, "shelf", 2, 1)},
		},
	}}, nil)

	s.AddPatient(domain.Patient{
		PatientSummary: domain.PatientSummary{
			ID: FixtureNoVisitsID, LegacyPatientID: "LEG-P-000303", FirstName: "Neema", LastName: "Placeholder",
			Sex: "female", Status: "needs_review", RegistrationDate: domain.NewDate(created), ActiveChartNumber: ptr("CH-000303"),
		},
		ReviewReason: ptr("Date of birth not recorded in legacy system"),
		CreatedAt:    created, UpdatedAt: created,
	}, []domain.Chart{{
		ID: 3, LegacyChartNumber: "CH-000303", Status: "active", CreatedAt: created,
		Volumes: []domain.ChartVolume{{ID: 5, VolumeNumber: 1, Status: "on_shelf", Location: loc(800, "Records Room B", 1, "shelf", 1, 1)}},
	}}, nil)

	for i := range FixtureFillerCount {
		id := int64(4 + i)
		s.AddPatient(domain.Patient{
			PatientSummary: domain.PatientSummary{
				ID: id, LegacyPatientID: fmt.Sprintf("LEG-P-%06d", 1000+id), FirstName: "Filler", LastName: fmt.Sprintf("Patient%02d", id),
				Sex: "unknown", Status: "active", RegistrationDate: domain.NewDate(created),
			},
			CreatedAt: created, UpdatedAt: created,
		}, nil, nil)
	}
	return s
}
