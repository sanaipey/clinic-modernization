//go:build integration

// Database integration tests: real MySQL, real SQL, real constraints.
//
// Run inside the private compose network (MySQL has no host port):
//
//	scripts/test-integration.sh
//
// Each run creates throwaway databases named workbench_it_*, applies the
// committed migration + seed files, and drops them afterwards. The demo
// database (clinic_workbench) is only read, never modified.
//
// Environment:
//
//	WORKBENCH_IT_DSN      required; the workbench_it account, which has
//	                      privileges only on databases named workbench_it_*
//	WORKBENCH_IT_APP_DSN  optional; the read-only runtime account, used to
//	                      prove it cannot write and to locate the demo database
package mysql

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	driver "github.com/go-sql-driver/mysql"

	"clinic-modernization/backend/internal/domain"
	"clinic-modernization/backend/internal/seed"
)

const (
	schemaFile = "../../../../database/migrations/001_schema.sql"
	seedFile   = "../../../../database/seeds/002_synthetic_seed.sql"
)

var (
	adminCfg *driver.Config
	itDB     *sql.DB // throwaway database with schema + seed applied
	itName   string
	expected *seed.Dataset
)

func TestMain(m *testing.M) {
	os.Exit(runMain(m))
}

func runMain(m *testing.M) int {
	dsn := os.Getenv("WORKBENCH_IT_DSN")
	if dsn == "" {
		fmt.Fprintln(os.Stderr, "WORKBENCH_IT_DSN is not set; run scripts/test-integration.sh")
		return 1
	}
	var err error
	if adminCfg, err = driver.ParseDSN(dsn); err != nil {
		fmt.Fprintln(os.Stderr, "invalid WORKBENCH_IT_DSN (value not shown)")
		return 1
	}
	adminCfg.MultiStatements = true
	adminCfg.ParseTime = true
	adminCfg.Loc = time.UTC

	if expected, err = seed.Generate(seed.DefaultConfig()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	itName, itDB, err = createInitializedDB()
	if err != nil {
		fmt.Fprintln(os.Stderr, "initialize test database:", err)
		return 1
	}
	defer dropDB(itName)
	defer itDB.Close()
	return m.Run()
}

func openDB(name string) (*sql.DB, error) {
	c := adminCfg.Clone()
	c.DBName = name
	return sql.Open("mysql", c.FormatDSN())
}

// createInitializedDB creates workbench_it_<random> and applies the same
// files, in the same order, that the MySQL container applies at first start.
func createInitializedDB() (string, *sql.DB, error) {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	name := "workbench_it_" + hex.EncodeToString(b)

	admin, err := openDB("")
	if err != nil {
		return "", nil, err
	}
	defer admin.Close()
	if _, err := admin.Exec("CREATE DATABASE `" + name + "` CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci"); err != nil {
		return "", nil, fmt.Errorf("create database: %w", err)
	}
	db, err := openDB(name)
	if err != nil {
		return name, nil, err
	}
	for _, f := range []string{schemaFile, seedFile} {
		script, err := os.ReadFile(filepath.FromSlash(f))
		if err != nil {
			return name, nil, err
		}
		if _, err := db.Exec(string(script)); err != nil {
			return name, nil, fmt.Errorf("apply %s: %w", filepath.Base(f), err)
		}
	}
	return name, db, nil
}

func dropDB(name string) {
	if admin, err := openDB(""); err == nil {
		_, _ = admin.Exec("DROP DATABASE IF EXISTS `" + name + "`")
		admin.Close()
	}
}

func mysqlErrNo(err error) uint16 {
	var me *driver.MySQLError
	if errors.As(err, &me) {
		return me.Number
	}
	return 0
}

func count(t *testing.T, db *sql.DB, query string, args ...any) int {
	t.Helper()
	var n int
	if err := db.QueryRow(query, args...).Scan(&n); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	return n
}

// --- Initialization ----------------------------------------------------------

func TestInitializationAppliedMigrationsAndSeed(t *testing.T) {
	if n := count(t, itDB, "SELECT COUNT(*) FROM schema_migrations WHERE version IN ('001','002')"); n != 2 {
		t.Fatalf("schema_migrations has %d of 2 expected versions", n)
	}
	tables := map[string]int{
		"staff": len(expected.Staff), "providers": len(expected.Providers), "chart_locations": len(expected.Locations),
		"patients": len(expected.Patients), "patient_identifier_history": len(expected.IdentifierHistory),
		"patient_charts": len(expected.Charts), "chart_volumes": len(expected.Volumes),
		"visits": len(expected.Visits), "next_of_kin": len(expected.NextOfKin),
	}
	for table, want := range tables {
		if got := count(t, itDB, "SELECT COUNT(*) FROM "+table); got != want {
			t.Errorf("%s: %d rows, want %d", table, got, want)
		}
	}
	var charset string
	if err := itDB.QueryRow(`SELECT CCSA.character_set_name FROM information_schema.TABLES T
		JOIN information_schema.COLLATION_CHARACTER_SET_APPLICABILITY CCSA ON CCSA.collation_name = T.table_collation
		WHERE T.table_schema = ? AND T.table_name = 'patients'`, itName).Scan(&charset); err != nil || charset != "utf8mb4" {
		t.Errorf("patients charset = %q (%v), want utf8mb4", charset, err)
	}
}

// Initializing a second, fresh database from the same files must produce
// identical table contents (CHECKSUM TABLE compares every row).
func TestInitializationIsRepeatable(t *testing.T) {
	name2, db2, err := createInitializedDB()
	defer dropDB(name2)
	if err != nil {
		t.Fatal(err)
	}
	defer db2.Close()
	for _, table := range []string{"staff", "providers", "chart_locations", "patients", "patient_identifier_history",
		"patient_charts", "chart_volumes", "visits", "next_of_kin"} {
		sum := func(db *sql.DB, schema string) int64 {
			var name string
			var cs sql.NullInt64
			if err := db.QueryRow("CHECKSUM TABLE `"+schema+"`."+table).Scan(&name, &cs); err != nil {
				t.Fatalf("checksum %s: %v", table, err)
			}
			return cs.Int64
		}
		if a, b := sum(itDB, itName), sum(db2, name2); a != b || a == 0 {
			t.Errorf("%s checksum differs between initializations: %d vs %d", table, a, b)
		}
	}
}

// --- Constraints (each runs in a transaction that is rolled back) ------------

func expectErrNo(t *testing.T, want uint16, query string, args ...any) {
	t.Helper()
	tx, err := itDB.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	_, err = tx.Exec(query, args...)
	if got := mysqlErrNo(err); got != want {
		t.Errorf("%s\n  got error %v (no. %d), want MySQL error %d", query, err, got, want)
	}
}

const (
	errDupEntry        = 1062
	errFKParentMissing = 1452
	errFKRowReferenced = 1451
	errCheckViolated   = 3819
	errTableAccessDeny = 1142
)

func TestForeignKeyConstraints(t *testing.T) {
	expectErrNo(t, errFKParentMissing, `INSERT INTO patient_charts (patient_id, legacy_chart_number) VALUES (999999, 'CH-IT-0001')`)
	expectErrNo(t, errFKParentMissing, `INSERT INTO chart_volumes (chart_id, volume_number, location_id) VALUES (1, 99, 999999)`)
	expectErrNo(t, errFKParentMissing, `INSERT INTO visits (patient_id, visit_date, status) VALUES (999999, '2026-01-01', 'completed')`)
	expectErrNo(t, errFKRowReferenced, `DELETE FROM patients WHERE id = 1`)        // has a chart
	expectErrNo(t, errFKRowReferenced, `DELETE FROM chart_locations WHERE id = 1`) // holds a volume
}

func TestUniqueIdentifierConstraints(t *testing.T) {
	p := expected.Patients[0]
	c := expected.Charts[0]
	v := expected.Volumes[0]
	expectErrNo(t, errDupEntry, `INSERT INTO patients (legacy_patient_id, first_name, last_name, sex, registration_date)
		VALUES (?, 'Dup', 'Test', 'female', '2020-01-01')`, p.LegacyPatientID)
	expectErrNo(t, errDupEntry, `INSERT INTO patient_charts (patient_id, legacy_chart_number) VALUES (?, ?)`, p.ID, c.LegacyChartNumber)
	expectErrNo(t, errDupEntry, `INSERT INTO chart_volumes (chart_id, volume_number, location_id)
		VALUES (?, ?, (SELECT MAX(id) FROM chart_locations))`, v.ChartID, v.VolumeNumber)
	expectErrNo(t, errDupEntry, `INSERT INTO chart_volumes (chart_id, volume_number, location_id) VALUES (?, 99, ?)`, v.ChartID, v.LocationID)
	expectErrNo(t, errDupEntry, `INSERT INTO chart_locations (records_room, cabinet, unit_type, unit_number, file_position)
		VALUES ('Records Room A', 1, 'shelf', 1, 1)`)
}

func TestCheckConstraints(t *testing.T) {
	expectErrNo(t, errCheckViolated, `INSERT INTO patients (legacy_patient_id, first_name, last_name, sex, status, registration_date)
		VALUES ('LEG-P-IT-1', 'A', 'B', 'male', 'needs_review', '2020-01-01')`)
	expectErrNo(t, errCheckViolated, `INSERT INTO patients (legacy_patient_id, first_name, last_name, sex, date_of_birth, registration_date)
		VALUES ('LEG-P-IT-2', 'A', 'B', 'male', '2021-01-01', '2020-01-01')`)
	expectErrNo(t, errCheckViolated, `INSERT INTO chart_volumes (chart_id, volume_number, location_id)
		VALUES (1, 0, (SELECT MAX(id) FROM chart_locations))`)
}

// --- Repository implementation against real data -----------------------------

func TestStoreListAndCount(t *testing.T) {
	s := NewStore(itDB)
	ctx := context.Background()
	total, err := s.CountPatients(ctx)
	if err != nil || total != int64(len(expected.Patients)) {
		t.Fatalf("CountPatients = %d, %v", total, err)
	}
	page, err := s.ListPatients(ctx, 25, 50)
	if err != nil || len(page) != 25 || page[0].ID != 51 {
		t.Fatalf("ListPatients(25, 50): len=%d err=%v", len(page), err)
	}
	if page[0].LegacyPatientID != expected.Patients[50].LegacyPatientID || page[0].ActiveChartNumber == nil {
		t.Errorf("row mismatch: %+v", page[0])
	}
}

func TestStoreGetPatientWithHistoricalIdentifiers(t *testing.T) {
	h := expected.IdentifierHistory[0]
	p, err := NewStore(itDB).GetPatient(context.Background(), int64(h.PatientID))
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, got := range p.HistoricalIdentifiers {
		found = found || got.Value == h.Value
	}
	if !found {
		t.Errorf("historical identifier %s not returned: %+v", h.Value, p.HistoricalIdentifiers)
	}
	if _, err := NewStore(itDB).GetPatient(context.Background(), 99999999); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("unknown patient: %v", err)
	}
}

func TestStoreChartsWithMultipleVolumesAndLocations(t *testing.T) {
	// Find a chart with >= 3 volumes from the generator's own data.
	perChart := map[int]int{}
	for _, v := range expected.Volumes {
		perChart[v.ChartID]++
	}
	var patientID int64
	for _, c := range expected.Charts {
		if perChart[c.ID] >= 3 && c.Status == "active" {
			patientID = int64(c.PatientID)
			break
		}
	}
	if patientID == 0 {
		t.Fatal("seed has no chart with 3+ volumes")
	}
	charts, err := NewStore(itDB).ListChartsByPatient(context.Background(), patientID)
	if err != nil || len(charts) == 0 {
		t.Fatalf("ListChartsByPatient: %v %v", charts, err)
	}
	vols := charts[0].Volumes
	if len(vols) < 3 {
		t.Fatalf("want 3+ volumes, got %d", len(vols))
	}
	rooms := map[string]bool{}
	for i, v := range vols {
		if v.VolumeNumber != i+1 {
			t.Errorf("volume order: %+v", vols)
		}
		if !strings.HasPrefix(v.Location.DisplayPath, "Records Room ") || !strings.Contains(v.Location.DisplayPath, " → File ") {
			t.Errorf("display path %q", v.Location.DisplayPath)
		}
		rooms[v.Location.RecordsRoom] = true
	}
	if len(rooms) < 2 {
		t.Errorf("expected volumes in at least two rooms, got %v", rooms)
	}
}

func TestStoreVisitsEmptyForPatientWithoutVisits(t *testing.T) {
	has := map[int]bool{}
	for _, v := range expected.Visits {
		has[v.PatientID] = true
	}
	for _, p := range expected.Patients {
		if !has[p.ID] {
			visits, err := NewStore(itDB).ListVisitsByPatient(context.Background(), int64(p.ID))
			if err != nil || visits == nil || len(visits) != 0 {
				t.Fatalf("patient %d: visits=%v err=%v; want empty", p.ID, visits, err)
			}
			return
		}
	}
	t.Fatal("seed has no patient without visits")
}

func TestStoreSummaryMatchesSeed(t *testing.T) {
	sum, err := NewStore(itDB).GetSummary(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if sum.TotalPatients != int64(len(expected.Patients)) || sum.TotalCharts != int64(len(expected.Charts)) ||
		sum.TotalChartVolumes != int64(len(expected.Volumes)) {
		t.Errorf("summary %+v does not match seed", sum)
	}
}

// --- Least privilege -----------------------------------------------------------

func TestRuntimeAccountIsReadOnly(t *testing.T) {
	dsn := os.Getenv("WORKBENCH_IT_APP_DSN")
	if dsn == "" {
		t.Skip("WORKBENCH_IT_APP_DSN not set")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if n := count(t, db, "SELECT COUNT(*) FROM patients"); n == 0 {
		t.Error("read-only account should be able to SELECT patients")
	}
	for _, q := range []string{
		`INSERT INTO staff (staff_code, first_name, last_name, role) VALUES ('IT-X', 'A', 'B', 'receptionist')`,
		`UPDATE patients SET first_name = 'X' WHERE id = 1`,
		`DELETE FROM visits WHERE id = 1`,
	} {
		_, err := db.Exec(q)
		if got := mysqlErrNo(err); got != errTableAccessDeny {
			t.Errorf("%s\n  want access denied (1142), got %v", q, err)
		}
	}
}

// TestTestAccountCannotReadDemoDatabase proves the integration-test account is
// confined to workbench_it_* databases: it cannot read or change the demo data.
func TestTestAccountCannotReadDemoDatabase(t *testing.T) {
	appDSN := os.Getenv("WORKBENCH_IT_APP_DSN")
	if appDSN == "" {
		t.Skip("WORKBENCH_IT_APP_DSN not set")
	}
	appCfg, err := driver.ParseDSN(appDSN)
	if err != nil || appCfg.DBName == "" {
		t.Fatal("WORKBENCH_IT_APP_DSN must name the demo database (value not shown)")
	}
	db, err := openDB("")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	demo := "`" + appCfg.DBName + "`"
	for _, q := range []string{
		"SELECT COUNT(*) FROM " + demo + ".patients",
		"DELETE FROM " + demo + ".visits WHERE id = 1",
	} {
		_, err := db.Exec(q)
		if got := mysqlErrNo(err); got != errTableAccessDeny {
			t.Errorf("%s\n  want access denied (1142), got %v", q, err)
		}
	}
}
