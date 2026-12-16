// Package seed generates the deterministic, fully synthetic demonstration
// dataset for the legacy MySQL schema (database/migrations/001_schema.sql).
//
// Determinism: all randomness comes from one math/rand/v2 PCG source seeded
// from Config.Seed, and "today" is the fixed Config.ReferenceDate, so the same
// Config always yields byte-identical SQL. No real patient data, clinic
// spreadsheets or real identification numbers are used: every identifier uses
// an obviously synthetic format (SYN-..., LEG-P-..., CH-...).
package seed

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"time"
)

// Config controls dataset generation.
type Config struct {
	Seed          uint64
	Patients      int
	ReferenceDate time.Time // acts as "today"; no generated date is later than this
}

// DefaultSeed is the seed used for the committed seed file.
const DefaultSeed uint64 = 20261214

// DefaultConfig returns the configuration used to produce database/seeds/002_synthetic_seed.sql.
func DefaultConfig() Config {
	return Config{Seed: DefaultSeed, Patients: 1000, ReferenceDate: day(2026, time.December, 1)}
}

// Row types mirror the SQL tables one-to-one.

type Staff struct {
	ID        int
	Code      string
	FirstName string
	LastName  string
	Role      string
}

type Provider struct {
	ID           int
	StaffID      int
	ProviderType string
	Specialty    string
}

type Location struct {
	ID           int
	RecordsRoom  string
	Cabinet      int
	UnitType     string
	UnitNumber   int
	FilePosition int
	Description  string
}

type Patient struct {
	ID               int
	LegacyPatientID  string
	FirstName        string
	LastName         string
	Sex              string
	DateOfBirth      *time.Time
	Phone            string // "" = not recorded
	NationalIDRef    string // "" = not recorded
	Status           string
	ReviewReason     string
	RegistrationDate time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type IdentifierHistory struct {
	ID        int
	PatientID int
	Type      string
	Value     string
	ValidFrom *time.Time
	ValidTo   *time.Time
	Note      string
}

type Chart struct {
	ID                int
	PatientID         int
	LegacyChartNumber string
	Status            string
	CreatedAt         time.Time
}

type Volume struct {
	ID           int
	ChartID      int
	VolumeNumber int
	LocationID   int
	Status       string
	CreatedAt    time.Time
}

type Visit struct {
	ID         int
	PatientID  int
	ProviderID int // 0 = no provider (e.g. cancelled)
	VisitDate  time.Time
	Status     string
	CreatedAt  time.Time
}

type NextOfKin struct {
	ID           int
	PatientID    int
	FullName     string
	Relationship string
	Phone        string
}

// Dataset is the complete generated dataset, in insertion order.
type Dataset struct {
	Staff             []Staff
	Providers         []Provider
	Locations         []Location
	Patients          []Patient
	IdentifierHistory []IdentifierHistory
	Charts            []Chart
	Volumes           []Volume
	Visits            []Visit
	NextOfKin         []NextOfKin
}

// Fictional name pools. Combinations are random; any resemblance to a real
// person is coincidental and every identifier attached is synthetic.
var (
	femaleNames = []string{"Mary", "Grace", "Faith", "Mercy", "Joyce", "Esther", "Lucy", "Ann", "Jane", "Catherine",
		"Agnes", "Beatrice", "Caroline", "Dorcas", "Eunice", "Gladys", "Irene", "Janet", "Lilian", "Margaret",
		"Nancy", "Purity", "Rose", "Sarah", "Susan", "Tabitha", "Winnie", "Amina", "Zawadi", "Neema",
		"Akinyi", "Achieng", "Wambui", "Njeri", "Chebet", "Nafula"}
	maleNames = []string{"John", "Peter", "James", "Joseph", "David", "Daniel", "Samuel", "Paul", "Stephen", "Michael",
		"Moses", "Isaac", "Kevin", "Brian", "Dennis", "George", "Francis", "Charles", "Patrick", "Simon",
		"Victor", "Collins", "Emmanuel", "Hassan", "Omar", "Baraka", "Juma", "Kiprono", "Evans", "Felix"}
	familyNames = []string{"Kamau", "Mwangi", "Otieno", "Ochieng", "Wanjiku", "Wanjiru", "Njoroge", "Kariuki", "Kimani",
		"Omondi", "Odhiambo", "Onyango", "Kiprotich", "Kipchumba", "Cheruiyot", "Mutua", "Musyoka", "Wambua",
		"Mutiso", "Wekesa", "Wafula", "Barasa", "Juma", "Hassan", "Ali", "Mohamed", "Nyambura", "Gitau",
		"Macharia", "Ndungu", "Kiplagat", "Rotich", "Langat", "Koech", "Oduor", "Owino", "Makori", "Nyaboke",
		"Moraa", "Ongeri", "Kiptoo", "Chege"}
	reviewReasons = []string{
		"Possible duplicate registration",
		"Date of birth not recorded in legacy system",
		"Chart volume reported missing",
		"Legacy identifier conflict",
	}
	relationships = []string{"Spouse", "Parent", "Child", "Sibling", "Guardian", "Friend"}
)

// similarNames are fixed edge-case patients (IDs 11..) for duplicate detection
// and case-insensitive search work: identical names, near-identical spellings
// and an all-uppercase legacy entry.
var similarNames = []struct{ first, last, sex string }{
	{"Mary", "Wanjiku", "female"},
	{"Mary", "Wanjiku", "female"},
	{"Mary", "Wanjiru", "female"},
	{"Marie", "Wanjiku", "female"},
	{"MARY", "WANJIKU", "female"},
	{"John", "Otieno", "male"},
	{"John", "Otieno", "male"},
	{"Jon", "Otieno", "male"},
	{"John", "Ochieng", "male"},
}

const similarNamesFirstID = 11

type room struct {
	name, unitType, description string
	cabinets, units, positions  int
	archive                     bool
}

var rooms = []room{
	{"Records Room A", "shelf", "Main records room, ground floor", 4, 5, 40, false},
	{"Records Room B", "shelf", "Overflow records room, first floor", 4, 5, 40, false},
	{"Records Room C (Archive)", "drawer", "Archive room for older chart volumes", 2, 4, 30, true},
}

type generator struct {
	cfg Config
	r   *rand.Rand
	ds  *Dataset

	activeSlots, archiveSlots []int // location IDs, consumed in order
	nextActive, nextArchive   int
}

// Generate builds the dataset described by cfg.
func Generate(cfg Config) (*Dataset, error) {
	if cfg.Patients < 50 {
		return nil, fmt.Errorf("seed: need at least 50 patients to include all edge cases, got %d", cfg.Patients)
	}
	if cfg.ReferenceDate.IsZero() {
		return nil, fmt.Errorf("seed: reference date is required")
	}
	g := &generator{
		cfg: cfg,
		r:   rand.New(rand.NewPCG(cfg.Seed, cfg.Seed^0x9E3779B97F4A7C15)),
		ds:  &Dataset{},
	}
	g.genStaff()
	g.genLocations()
	if err := g.genPatients(); err != nil {
		return nil, err
	}
	return g.ds, nil
}

func (g *generator) genStaff() {
	type spec struct {
		role, providerType, specialty string
	}
	specs := []spec{
		{"receptionist", "", ""}, {"receptionist", "", ""}, {"receptionist", "", ""}, {"receptionist", "", ""},
		{"records_clerk", "", ""}, {"records_clerk", "", ""},
		{"administrator", "", ""},
		{"nurse", "nurse", "Triage"}, {"nurse", "nurse", "Maternal and Child Health"},
		{"clinical_officer", "clinical_officer", "General Outpatient"},
		{"clinical_officer", "clinical_officer", "General Outpatient"},
		{"clinical_officer", "clinical_officer", "Chronic Care"},
		{"doctor", "doctor", "General Practice"},
		{"doctor", "doctor", "Paediatrics"},
		{"doctor", "doctor", "Obstetrics and Gynaecology"},
	}
	for i, s := range specs {
		id := i + 1
		first := g.pick(femaleNames)
		if g.r.IntN(2) == 0 {
			first = g.pick(maleNames)
		}
		g.ds.Staff = append(g.ds.Staff, Staff{
			ID: id, Code: fmt.Sprintf("SYN-STF-%03d", id),
			FirstName: first, LastName: g.pick(familyNames), Role: s.role,
		})
		if s.providerType != "" {
			g.ds.Providers = append(g.ds.Providers, Provider{
				ID: len(g.ds.Providers) + 1, StaffID: id, ProviderType: s.providerType, Specialty: s.specialty,
			})
		}
	}
}

func (g *generator) genLocations() {
	id := 0
	for _, rm := range rooms {
		for c := 1; c <= rm.cabinets; c++ {
			for u := 1; u <= rm.units; u++ {
				for p := 1; p <= rm.positions; p++ {
					id++
					g.ds.Locations = append(g.ds.Locations, Location{
						ID: id, RecordsRoom: rm.name, Cabinet: c, UnitType: rm.unitType,
						UnitNumber: u, FilePosition: p, Description: rm.description,
					})
					if rm.archive {
						g.archiveSlots = append(g.archiveSlots, id)
					} else {
						g.activeSlots = append(g.activeSlots, id)
					}
				}
			}
		}
	}
}

func (g *generator) takeSlot(archive bool) (int, error) {
	if archive {
		if g.nextArchive >= len(g.archiveSlots) {
			return 0, fmt.Errorf("seed: archive filing slots exhausted; reduce patient count or add rooms")
		}
		g.nextArchive++
		return g.archiveSlots[g.nextArchive-1], nil
	}
	if g.nextActive >= len(g.activeSlots) {
		return 0, fmt.Errorf("seed: active filing slots exhausted; reduce patient count or add rooms")
	}
	g.nextActive++
	return g.activeSlots[g.nextActive-1], nil
}

func (g *generator) genPatients() error {
	ref := g.cfg.ReferenceDate
	earliestDOB := day(1936, time.January, 1)
	latestDOB := ref.AddDate(0, -6, 0)
	earliestRegistration := day(2008, time.January, 1)

	for id := 1; id <= g.cfg.Patients; id++ {
		p := Patient{ID: id}

		// --- names and sex ---
		if k := id - similarNamesFirstID; k >= 0 && k < len(similarNames) {
			p.FirstName, p.LastName, p.Sex = similarNames[k].first, similarNames[k].last, similarNames[k].sex
		} else {
			switch roll := g.r.IntN(1000); {
			case roll < 520:
				p.Sex, p.FirstName = "female", g.pick(femaleNames)
			case roll < 995:
				p.Sex, p.FirstName = "male", g.pick(maleNames)
			default:
				p.Sex, p.FirstName = "unknown", g.pick(femaleNames)
			}
			p.LastName = g.pick(familyNames)
		}

		// --- identifiers: unique by construction (disjoint ranges per id) ---
		p.LegacyPatientID = fmt.Sprintf("LEG-P-%06d", 1000+id*3+g.r.IntN(3))
		if g.r.IntN(100) < 85 {
			p.NationalIDRef = fmt.Sprintf("SYN-NID-%07d", 1000000+id*7+g.r.IntN(7))
		}
		if g.r.IntN(100) < 80 {
			p.Phone = fmt.Sprintf("SYN-07%02d-%06d", g.r.IntN(100), g.r.IntN(1000000))
		}

		// --- dates ---
		dob := g.dateBetween(earliestDOB, latestDOB)
		regStart := earliestRegistration
		if dob.After(regStart) {
			regStart = dob
		}
		p.RegistrationDate = g.dateBetween(regStart, ref.AddDate(0, 0, -1))
		p.DateOfBirth = &dob
		p.CreatedAt = p.RegistrationDate.Add(time.Duration(8*60+g.r.IntN(9*60)) * time.Minute)
		p.UpdatedAt = p.CreatedAt

		// --- status ---
		switch roll := g.r.IntN(100); {
		case roll < 88:
			p.Status = "active"
		case roll < 94:
			p.Status = "inactive"
		case roll < 96:
			p.Status = "deceased"
		default:
			p.Status = "needs_review"
		}
		if p.Status == "needs_review" {
			p.ReviewReason = g.pick(reviewReasons)
			if p.ReviewReason == reviewReasons[1] {
				p.DateOfBirth = nil
			}
		}
		if p.Status != "active" {
			p.UpdatedAt = g.dateBetween(p.RegistrationDate, ref.AddDate(0, 0, -1)).Add(10 * time.Hour)
			if p.UpdatedAt.Before(p.CreatedAt) {
				p.UpdatedAt = p.CreatedAt
			}
		}
		g.ds.Patients = append(g.ds.Patients, p)

		// --- historical identifiers (~4% patient IDs, ~2% chart numbers) ---
		if g.r.IntN(100) < 4 {
			to := p.RegistrationDate
			from := g.dateBetween(day(2000, time.January, 1), day(2007, time.December, 31))
			g.ds.IdentifierHistory = append(g.ds.IdentifierHistory, IdentifierHistory{
				ID: len(g.ds.IdentifierHistory) + 1, PatientID: id, Type: "legacy_patient_id",
				Value: fmt.Sprintf("OLD-P-%05d", id), ValidFrom: &from, ValidTo: &to,
				Note: "Re-registered under a new legacy patient ID",
			})
		}
		if g.r.IntN(100) < 2 {
			g.ds.IdentifierHistory = append(g.ds.IdentifierHistory, IdentifierHistory{
				ID: len(g.ds.IdentifierHistory) + 1, PatientID: id, Type: "legacy_chart_number",
				Value: fmt.Sprintf("OLD-CH-%05d", id),
				Note:  "Chart renumbered during records-room reorganization",
			})
		}

		if err := g.genCharts(p); err != nil {
			return err
		}
		g.genVisits(p)
		g.genNextOfKin(p)
	}
	return nil
}

func (g *generator) genCharts(p Patient) error {
	// Volume count distribution: 70% 1, 20% 2, 8% 3, 2% 4.
	n := 1
	switch roll := g.r.IntN(100); {
	case roll >= 98:
		n = 4
	case roll >= 90:
		n = 3
	case roll >= 70:
		n = 2
	}
	chart := Chart{
		ID: len(g.ds.Charts) + 1, PatientID: p.ID,
		LegacyChartNumber: fmt.Sprintf("CH-%06d", 24000+p.ID*2),
		Status:            "active", CreatedAt: p.CreatedAt,
	}
	g.ds.Charts = append(g.ds.Charts, chart)
	for v := 1; v <= n; v++ {
		// Older volumes of thick charts (all but the newest two) live in the archive room.
		archive := n >= 3 && v <= n-2
		loc, err := g.takeSlot(archive)
		if err != nil {
			return err
		}
		status := "on_shelf"
		if archive {
			status = "archived"
		} else if v == n {
			switch roll := g.r.IntN(100); {
			case p.ReviewReason == reviewReasons[2]:
				status = "missing"
			case roll < 4:
				status = "checked_out"
			}
		}
		// Each new volume is opened on or after the previous one.
		created := p.CreatedAt
		if v > 1 {
			prev := g.ds.Volumes[len(g.ds.Volumes)-1].CreatedAt.Truncate(24 * time.Hour)
			created = g.dateBetween(prev, g.cfg.ReferenceDate.AddDate(0, 0, -1)).Add(17 * time.Hour)
		}
		g.ds.Volumes = append(g.ds.Volumes, Volume{
			ID: len(g.ds.Volumes) + 1, ChartID: chart.ID, VolumeNumber: v, LocationID: loc,
			Status: status, CreatedAt: created,
		})
	}
	// ~1%: an older, archived second chart from a previous registration.
	if g.r.IntN(100) < 1 {
		old := Chart{
			ID: len(g.ds.Charts) + 1, PatientID: p.ID,
			LegacyChartNumber: fmt.Sprintf("CH-%06d", 24000+p.ID*2+1),
			Status:            "archived", CreatedAt: p.CreatedAt,
		}
		g.ds.Charts = append(g.ds.Charts, old)
		loc, err := g.takeSlot(true)
		if err != nil {
			return err
		}
		g.ds.Volumes = append(g.ds.Volumes, Volume{
			ID: len(g.ds.Volumes) + 1, ChartID: old.ID, VolumeNumber: 1, LocationID: loc,
			Status: "archived", CreatedAt: p.CreatedAt,
		})
	}
	return nil
}

func (g *generator) genVisits(p Patient) {
	if g.r.IntN(100) < 10 { // ~10% of patients have no visit history
		return
	}
	count := 1 + g.r.IntN(g.r.IntN(12)+1)
	dates := make([]time.Time, count)
	for i := range dates {
		dates[i] = g.dateBetween(p.RegistrationDate, g.cfg.ReferenceDate.AddDate(0, 0, -1))
	}
	slices.SortFunc(dates, func(a, b time.Time) int { return a.Compare(b) })
	for _, d := range dates {
		v := Visit{ID: len(g.ds.Visits) + 1, PatientID: p.ID, VisitDate: d, CreatedAt: d.Add(8 * time.Hour)}
		switch roll := g.r.IntN(100); {
		case roll < 88:
			v.Status = "completed"
		case roll < 95:
			v.Status = "no_show"
		default:
			v.Status = "cancelled"
		}
		if v.Status != "cancelled" {
			v.ProviderID = g.ds.Providers[g.r.IntN(len(g.ds.Providers))].ID
		}
		g.ds.Visits = append(g.ds.Visits, v)
	}
}

func (g *generator) genNextOfKin(p Patient) {
	n := 0
	switch roll := g.r.IntN(100); {
	case roll < 10:
		n = 2
	case roll < 70:
		n = 1
	}
	minor := p.DateOfBirth != nil && p.DateOfBirth.AddDate(18, 0, 0).After(g.cfg.ReferenceDate)
	for range n {
		rel := g.pick(relationships)
		if minor {
			rel = []string{"Parent", "Guardian"}[g.r.IntN(2)]
		}
		first := g.pick(femaleNames)
		if g.r.IntN(2) == 0 {
			first = g.pick(maleNames)
		}
		last := p.LastName
		if g.r.IntN(3) == 0 {
			last = g.pick(familyNames)
		}
		k := NextOfKin{ID: len(g.ds.NextOfKin) + 1, PatientID: p.ID, FullName: first + " " + last, Relationship: rel}
		if g.r.IntN(100) < 70 {
			k.Phone = fmt.Sprintf("SYN-07%02d-%06d", g.r.IntN(100), g.r.IntN(1000000))
		}
		g.ds.NextOfKin = append(g.ds.NextOfKin, k)
	}
}

func (g *generator) pick(s []string) string { return s[g.r.IntN(len(s))] }

// dateBetween returns a uniformly random calendar date in [from, to] (UTC midnight).
func (g *generator) dateBetween(from, to time.Time) time.Time {
	days := int(to.Sub(from).Hours() / 24)
	if days <= 0 {
		return from
	}
	return from.AddDate(0, 0, g.r.IntN(days+1))
}

func day(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }
