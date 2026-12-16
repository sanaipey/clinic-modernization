// Package domain holds the Workbench's core types. It has no dependencies on
// HTTP, SQL or any other infrastructure, so every other layer can share it.
package domain

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// ErrNotFound is returned by repositories and services when a requested
// record does not exist. Handlers translate it to HTTP 404.
var ErrNotFound = errors.New("not found")

// Date is a calendar date with no time-of-day, serialized as "YYYY-MM-DD".
type Date struct{ time.Time }

// NewDate truncates t to a UTC calendar date.
func NewDate(t time.Time) Date {
	y, m, d := t.Date()
	return Date{time.Date(y, m, d, 0, 0, 0, 0, time.UTC)}
}

// DatePtr is a convenience for optional dates.
func DatePtr(t time.Time) *Date { d := NewDate(t); return &d }

func (d Date) String() string { return d.Format(time.DateOnly) }

// MarshalJSON renders the date as "YYYY-MM-DD".
func (d Date) MarshalJSON() ([]byte, error) { return []byte(`"` + d.String() + `"`), nil }

// PatientSummary is the list-view projection of a patient.
type PatientSummary struct {
	ID                int64   `json:"id"`
	LegacyPatientID   string  `json:"legacy_patient_id"`
	FirstName         string  `json:"first_name"`
	LastName          string  `json:"last_name"`
	Sex               string  `json:"sex"`
	DateOfBirth       *Date   `json:"date_of_birth"`
	Status            string  `json:"status"`
	RegistrationDate  Date    `json:"registration_date"`
	ActiveChartNumber *string `json:"active_chart_number"`
}

// Patient is the full synthetic demographic record.
type Patient struct {
	PatientSummary
	PhoneNumber           *string                `json:"phone_number"`
	NationalIDRef         *string                `json:"national_id_ref"`
	ReviewReason          *string                `json:"review_reason"`
	LastVisitDate         *Date                  `json:"last_visit_date"`
	CreatedAt             time.Time              `json:"created_at"`
	UpdatedAt             time.Time              `json:"updated_at"`
	HistoricalIdentifiers []HistoricalIdentifier `json:"historical_identifiers"`
}

// HistoricalIdentifier is an identifier a patient or chart was previously known by.
type HistoricalIdentifier struct {
	Type      string  `json:"type"`
	Value     string  `json:"value"`
	ValidFrom *Date   `json:"valid_from"`
	ValidTo   *Date   `json:"valid_to"`
	Note      *string `json:"note"`
}

// ChartLocation is a physical filing slot.
type ChartLocation struct {
	ID           int64   `json:"id"`
	RecordsRoom  string  `json:"records_room"`
	Cabinet      int     `json:"cabinet"`
	UnitType     string  `json:"unit_type"` // "shelf" or "drawer"
	UnitNumber   int     `json:"unit_number"`
	FilePosition int     `json:"file_position"`
	Description  *string `json:"description"`
	DisplayPath  string  `json:"display_path"`
}

// Path renders the retrieval path, e.g. "Records Room A → Cabinet 2 → Shelf 4 → File 18".
func (l ChartLocation) Path() string {
	unit := l.UnitType
	if unit != "" {
		unit = strings.ToUpper(unit[:1]) + unit[1:]
	}
	return fmt.Sprintf("%s → Cabinet %d → %s %d → File %d", l.RecordsRoom, l.Cabinet, unit, l.UnitNumber, l.FilePosition)
}

// ChartVolume is one physical volume of a chart.
type ChartVolume struct {
	ID           int64         `json:"id"`
	VolumeNumber int           `json:"volume_number"`
	Status       string        `json:"status"`
	Location     ChartLocation `json:"location"`
}

// Chart is a physical patient chart with its volumes, ordered by volume number.
type Chart struct {
	ID                int64         `json:"id"`
	LegacyChartNumber string        `json:"legacy_chart_number"`
	Status            string        `json:"status"`
	CreatedAt         time.Time     `json:"created_at"`
	Volumes           []ChartVolume `json:"volumes"`
}

// ProviderRef identifies the provider associated with a visit.
type ProviderRef struct {
	ID           int64   `json:"id"`
	DisplayName  string  `json:"display_name"`
	ProviderType string  `json:"provider_type"`
	Specialty    *string `json:"specialty"`
}

// Visit is a basic visit record (no clinical content).
type Visit struct {
	ID        int64        `json:"id"`
	VisitDate Date         `json:"visit_date"`
	Status    string       `json:"status"`
	Provider  *ProviderRef `json:"provider"`
}

// Summary holds aggregate counts for the dashboard. It contains no patient data.
type Summary struct {
	TotalPatients         int64 `json:"total_patients"`
	TotalCharts           int64 `json:"total_charts"`
	TotalChartVolumes     int64 `json:"total_chart_volumes"`
	PatientsNeedingReview int64 `json:"patients_needing_review"`
}
