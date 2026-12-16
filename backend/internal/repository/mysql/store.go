// Package mysql implements repository.Store against the synthetic legacy
// MySQL database using database/sql. Every query is parameterized (? placeholders);
// no request value is ever concatenated into SQL.
package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql" // registers the "mysql" driver

	"clinic-modernization/backend/internal/config"
	"clinic-modernization/backend/internal/domain"
	"clinic-modernization/backend/internal/repository"
)

// Open creates a connection pool. It does not require the database to be up
// yet: readiness (/ready) reports reachability separately from process liveness.
func Open(cfg config.DBConfig) (*sql.DB, error) {
	db, err := sql.Open("mysql", cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("mysql: open: %w", err)
	}
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	db.SetConnMaxIdleTime(5 * time.Minute)
	return db, nil
}

// Store is the MySQL implementation of repository.Store.
type Store struct{ db *sql.DB }

var _ repository.Store = (*Store)(nil)

// NewStore wraps an open pool.
func NewStore(db *sql.DB) *Store { return &Store{db: db} }

func (s *Store) Ping(ctx context.Context) error { return s.db.PingContext(ctx) }

const patientSummaryColumns = `
	p.id, p.legacy_patient_id, p.first_name, p.last_name, p.sex, p.date_of_birth, p.status, p.registration_date,
	(SELECT c.legacy_chart_number FROM patient_charts c
	  WHERE c.patient_id = p.id AND c.status = 'active' ORDER BY c.id LIMIT 1) AS active_chart_number`

type scanner interface{ Scan(dest ...any) error }

func scanSummary(row scanner, extra ...any) (domain.PatientSummary, error) {
	var (
		p     domain.PatientSummary
		dob   sql.NullTime
		reg   time.Time
		chart sql.NullString
	)
	dest := append([]any{&p.ID, &p.LegacyPatientID, &p.FirstName, &p.LastName, &p.Sex, &dob, &p.Status, &reg, &chart}, extra...)
	if err := row.Scan(dest...); err != nil {
		return p, err
	}
	p.DateOfBirth = nullDate(dob)
	p.RegistrationDate = domain.NewDate(reg)
	p.ActiveChartNumber = nullString(chart)
	return p, nil
}

func (s *Store) ListPatients(ctx context.Context, limit, offset int) ([]domain.PatientSummary, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT `+patientSummaryColumns+` FROM patients p ORDER BY p.id LIMIT ? OFFSET ?`, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("mysql: list patients: %w", err)
	}
	defer rows.Close()
	out := make([]domain.PatientSummary, 0, limit)
	for rows.Next() {
		p, err := scanSummary(rows)
		if err != nil {
			return nil, fmt.Errorf("mysql: scan patient: %w", err)
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("mysql: list patients: %w", err)
	}
	return out, nil
}

func (s *Store) CountPatients(ctx context.Context) (int64, error) {
	var n int64
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM patients`).Scan(&n); err != nil {
		return 0, fmt.Errorf("mysql: count patients: %w", err)
	}
	return n, nil
}

func (s *Store) PatientExists(ctx context.Context, id int64) (bool, error) {
	var one int
	err := s.db.QueryRowContext(ctx, `SELECT 1 FROM patients WHERE id = ?`, id).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("mysql: patient exists: %w", err)
	}
	return true, nil
}

func (s *Store) GetPatient(ctx context.Context, id int64) (domain.Patient, error) {
	var (
		p         domain.Patient
		phone     sql.NullString
		nid       sql.NullString
		reason    sql.NullString
		lastVisit sql.NullTime
	)
	row := s.db.QueryRowContext(ctx, `SELECT `+patientSummaryColumns+`,
		p.phone_number, p.national_id_ref, p.review_reason, p.created_at, p.updated_at,
		(SELECT MAX(v.visit_date) FROM visits v WHERE v.patient_id = p.id AND v.status = 'completed') AS last_visit_date
		FROM patients p WHERE p.id = ?`, id)
	summary, err := scanSummary(row, &phone, &nid, &reason, &p.CreatedAt, &p.UpdatedAt, &lastVisit)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Patient{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Patient{}, fmt.Errorf("mysql: get patient: %w", err)
	}
	p.PatientSummary = summary
	p.PhoneNumber, p.NationalIDRef, p.ReviewReason = nullString(phone), nullString(nid), nullString(reason)
	p.LastVisitDate = nullDate(lastVisit)

	p.HistoricalIdentifiers, err = s.historicalIdentifiers(ctx, id)
	if err != nil {
		return domain.Patient{}, err
	}
	return p, nil
}

func (s *Store) historicalIdentifiers(ctx context.Context, patientID int64) ([]domain.HistoricalIdentifier, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT identifier_type, identifier_value, valid_from, valid_to, note
		FROM patient_identifier_history WHERE patient_id = ? ORDER BY id`, patientID)
	if err != nil {
		return nil, fmt.Errorf("mysql: identifier history: %w", err)
	}
	defer rows.Close()
	out := []domain.HistoricalIdentifier{}
	for rows.Next() {
		var (
			h        domain.HistoricalIdentifier
			from, to sql.NullTime
			note     sql.NullString
		)
		if err := rows.Scan(&h.Type, &h.Value, &from, &to, &note); err != nil {
			return nil, fmt.Errorf("mysql: scan identifier history: %w", err)
		}
		h.ValidFrom, h.ValidTo, h.Note = nullDate(from), nullDate(to), nullString(note)
		out = append(out, h)
	}
	return out, rows.Err()
}

func (s *Store) ListChartsByPatient(ctx context.Context, patientID int64) ([]domain.Chart, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT c.id, c.legacy_chart_number, c.status, c.created_at,
		       v.id, v.volume_number, v.status,
		       l.id, l.records_room, l.cabinet, l.unit_type, l.unit_number, l.file_position, l.description
		FROM patient_charts c
		LEFT JOIN chart_volumes v   ON v.chart_id = c.id
		LEFT JOIN chart_locations l ON l.id = v.location_id
		WHERE c.patient_id = ?
		ORDER BY (c.status = 'active') DESC, c.id, v.volume_number`, patientID)
	if err != nil {
		return nil, fmt.Errorf("mysql: list charts: %w", err)
	}
	defer rows.Close()

	charts := []domain.Chart{}
	for rows.Next() {
		var (
			c                                      domain.Chart
			volID, volNum, locID                   sql.NullInt64
			cabinet, unitNumber, filePosition      sql.NullInt64
			volStatus, room, unitType, description sql.NullString
		)
		if err := rows.Scan(&c.ID, &c.LegacyChartNumber, &c.Status, &c.CreatedAt,
			&volID, &volNum, &volStatus,
			&locID, &room, &cabinet, &unitType, &unitNumber, &filePosition, &description); err != nil {
			return nil, fmt.Errorf("mysql: scan chart: %w", err)
		}
		// Rows arrive grouped by chart; start a new chart when the ID changes.
		if len(charts) == 0 || charts[len(charts)-1].ID != c.ID {
			c.Volumes = []domain.ChartVolume{}
			charts = append(charts, c)
		}
		if !volID.Valid {
			continue // chart with no volumes recorded
		}
		loc := domain.ChartLocation{
			ID: locID.Int64, RecordsRoom: room.String, Cabinet: int(cabinet.Int64), UnitType: unitType.String,
			UnitNumber: int(unitNumber.Int64), FilePosition: int(filePosition.Int64), Description: nullString(description),
		}
		loc.DisplayPath = loc.Path()
		cur := &charts[len(charts)-1]
		cur.Volumes = append(cur.Volumes, domain.ChartVolume{
			ID: volID.Int64, VolumeNumber: int(volNum.Int64), Status: volStatus.String, Location: loc,
		})
	}
	return charts, rows.Err()
}

func (s *Store) ListVisitsByPatient(ctx context.Context, patientID int64) ([]domain.Visit, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT v.id, v.visit_date, v.status,
		       pr.id, pr.provider_type, pr.specialty, s.first_name, s.last_name
		FROM visits v
		LEFT JOIN providers pr ON pr.id = v.provider_id
		LEFT JOIN staff s      ON s.id = pr.staff_id
		WHERE v.patient_id = ?
		ORDER BY v.visit_date DESC, v.id DESC`, patientID)
	if err != nil {
		return nil, fmt.Errorf("mysql: list visits: %w", err)
	}
	defer rows.Close()
	out := []domain.Visit{}
	for rows.Next() {
		var (
			v                                domain.Visit
			date                             time.Time
			provID                           sql.NullInt64
			provType, specialty, first, last sql.NullString
		)
		if err := rows.Scan(&v.ID, &date, &v.Status, &provID, &provType, &specialty, &first, &last); err != nil {
			return nil, fmt.Errorf("mysql: scan visit: %w", err)
		}
		v.VisitDate = domain.NewDate(date)
		if provID.Valid {
			v.Provider = &domain.ProviderRef{
				ID: provID.Int64, ProviderType: provType.String, Specialty: nullString(specialty),
				DisplayName: providerDisplayName(provType.String, first.String, last.String),
			}
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (s *Store) GetSummary(ctx context.Context) (domain.Summary, error) {
	var sum domain.Summary
	err := s.db.QueryRowContext(ctx, `SELECT
		(SELECT COUNT(*) FROM patients),
		(SELECT COUNT(*) FROM patient_charts),
		(SELECT COUNT(*) FROM chart_volumes),
		(SELECT COUNT(*) FROM patients WHERE status = 'needs_review')`).
		Scan(&sum.TotalPatients, &sum.TotalCharts, &sum.TotalChartVolumes, &sum.PatientsNeedingReview)
	if err != nil {
		return domain.Summary{}, fmt.Errorf("mysql: summary: %w", err)
	}
	return sum, nil
}

func providerDisplayName(providerType, first, last string) string {
	if providerType == "doctor" {
		return "Dr. " + first + " " + last
	}
	return first + " " + last
}

func nullString(s sql.NullString) *string {
	if !s.Valid {
		return nil
	}
	return &s.String
}

func nullDate(t sql.NullTime) *domain.Date {
	if !t.Valid {
		return nil
	}
	return domain.DatePtr(t.Time)
}
