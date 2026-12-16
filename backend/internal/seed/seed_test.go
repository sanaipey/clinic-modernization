package seed

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const committedSeedPath = "../../../database/seeds/002_synthetic_seed.sql"

func generateDefault(t *testing.T) *Dataset {
	t.Helper()
	ds, err := Generate(DefaultConfig())
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	return ds
}

func render(t *testing.T, cfg Config) []byte {
	t.Helper()
	ds, err := Generate(cfg)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	var buf bytes.Buffer
	if err := WriteSQL(&buf, ds, cfg); err != nil {
		t.Fatalf("WriteSQL: %v", err)
	}
	return buf.Bytes()
}

// Same config twice => identical bytes. This is the reproducibility guarantee.
func TestGenerateIsDeterministic(t *testing.T) {
	a := render(t, DefaultConfig())
	b := render(t, DefaultConfig())
	if !bytes.Equal(a, b) {
		t.Fatal("two runs with the same seed produced different SQL")
	}
	other := DefaultConfig()
	other.Seed++
	if bytes.Equal(a, render(t, other)) {
		t.Fatal("a different seed produced identical SQL; seed is not being used")
	}
}

// The committed seed file must be exactly what the generator produces, so
// nobody can hand-edit it (or slip real data into it) unnoticed.
func TestCommittedSeedFileMatchesGenerator(t *testing.T) {
	want := render(t, DefaultConfig())
	got, err := os.ReadFile(filepath.FromSlash(committedSeedPath))
	if err != nil {
		t.Fatalf("read committed seed: %v (regenerate with: cd backend && go run ./cmd/seedgen)", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("database/seeds/002_synthetic_seed.sql is out of date or was edited by hand; regenerate with: cd backend && go run ./cmd/seedgen")
	}
}

func TestRejectsTooFewPatients(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Patients = 10
	if _, err := Generate(cfg); err == nil {
		t.Fatal("expected error for too few patients")
	}
}

func TestCountsAndReferentialIntegrity(t *testing.T) {
	ds := generateDefault(t)
	if len(ds.Patients) != 1000 {
		t.Fatalf("patients = %d, want 1000", len(ds.Patients))
	}
	patients := map[int]bool{}
	for _, p := range ds.Patients {
		patients[p.ID] = true
	}
	charts := map[int]bool{}
	for _, c := range ds.Charts {
		charts[c.ID] = true
		if !patients[c.PatientID] {
			t.Fatalf("chart %d references missing patient %d", c.ID, c.PatientID)
		}
	}
	locations := map[int]bool{}
	for _, l := range ds.Locations {
		locations[l.ID] = true
	}
	usedSlots := map[int]bool{}
	for _, v := range ds.Volumes {
		if !charts[v.ChartID] || !locations[v.LocationID] {
			t.Fatalf("volume %d has dangling chart or location reference", v.ID)
		}
		if usedSlots[v.LocationID] {
			t.Fatalf("location %d holds more than one volume", v.LocationID)
		}
		usedSlots[v.LocationID] = true
	}
	providers := map[int]bool{}
	for _, p := range ds.Providers {
		providers[p.ID] = true
	}
	for _, v := range ds.Visits {
		if !patients[v.PatientID] || (v.ProviderID != 0 && !providers[v.ProviderID]) {
			t.Fatalf("visit %d has dangling reference", v.ID)
		}
	}
	for _, k := range ds.NextOfKin {
		if !patients[k.PatientID] {
			t.Fatalf("next_of_kin %d references missing patient", k.ID)
		}
	}
}

func TestBusinessIdentifiersAreUniqueAndSynthetic(t *testing.T) {
	ds := generateDefault(t)
	seen := map[string]bool{}
	check := func(kind, v, prefix string) {
		t.Helper()
		if v == "" {
			return
		}
		if !strings.HasPrefix(v, prefix) {
			t.Fatalf("%s %q lacks synthetic prefix %q", kind, v, prefix)
		}
		key := kind + ":" + v
		if seen[key] {
			t.Fatalf("duplicate %s %q", kind, v)
		}
		seen[key] = true
	}
	for _, p := range ds.Patients {
		check("legacy_patient_id", p.LegacyPatientID, "LEG-P-")
		check("national_id_ref", p.NationalIDRef, "SYN-NID-")
		if p.Phone != "" && !strings.HasPrefix(p.Phone, "SYN-") {
			t.Fatalf("phone %q is not obviously synthetic", p.Phone)
		}
	}
	for _, c := range ds.Charts {
		check("chart", c.LegacyChartNumber, "CH-")
	}
	for _, h := range ds.IdentifierHistory {
		check("history:"+h.Type, h.Value, "OLD-")
	}
}

// Every edge case promised in the requirements must actually be present.
func TestEdgeCasesArePresent(t *testing.T) {
	ds := generateDefault(t)

	volumesPerChart := map[int]int{}
	for _, v := range ds.Volumes {
		volumesPerChart[v.ChartID]++
	}
	multiVolume := 0
	for _, n := range volumesPerChart {
		if n > 1 {
			multiVolume++
		}
	}

	locRoom := map[int]string{}
	for _, l := range ds.Locations {
		locRoom[l.ID] = l.RecordsRoom
	}
	roomsPerChart := map[int]map[string]bool{}
	for _, v := range ds.Volumes {
		if roomsPerChart[v.ChartID] == nil {
			roomsPerChart[v.ChartID] = map[string]bool{}
		}
		roomsPerChart[v.ChartID][locRoom[v.LocationID]] = true
	}
	splitAcrossRooms := 0
	for _, r := range roomsPerChart {
		if len(r) > 1 {
			splitAcrossRooms++
		}
	}

	withVisits := map[int]bool{}
	for _, v := range ds.Visits {
		withVisits[v.PatientID] = true
	}
	noVisits, noPhone, needsReview, noDOB := 0, 0, 0, 0
	for _, p := range ds.Patients {
		if !withVisits[p.ID] {
			noVisits++
		}
		if p.Phone == "" {
			noPhone++
		}
		if p.Status == "needs_review" {
			needsReview++
			if p.ReviewReason == "" {
				t.Fatalf("patient %d needs review without a reason", p.ID)
			}
		}
		if p.DateOfBirth == nil {
			noDOB++
		}
	}

	nameCount := map[string]int{}
	for _, p := range ds.Patients {
		nameCount[strings.ToLower(p.FirstName+" "+p.LastName)]++
	}

	cases := []struct {
		name string
		got  int
	}{
		{"patients with multiple chart volumes", multiVolume},
		{"charts with volumes in different rooms", splitAcrossRooms},
		{"patients without visit history", noVisits},
		{"patients without phone number", noPhone},
		{"patients requiring record review", needsReview},
		{"patients without recorded date of birth", noDOB},
		{"historical identifiers", len(ds.IdentifierHistory)},
		{"case-insensitive duplicate name 'mary wanjiku'", nameCount["mary wanjiku"] - 1},
		{"duplicate name 'john otieno'", nameCount["john otieno"] - 1},
	}
	for _, c := range cases {
		if c.got < 1 {
			t.Errorf("edge case missing: %s (count=%d)", c.name, c.got)
		}
	}
}

func TestSQLEscaping(t *testing.T) {
	if got := str(`O'Brien\x`); got != `'O''Brien\\x'` {
		t.Fatalf("str() = %s", got)
	}
	if optStr("") != "NULL" {
		t.Fatal("empty optional string must be NULL")
	}
}
