package healthanalyze

import (
	"context"
	"math"
	"os"
	"strings"
	"testing"
	"time"

	"health/internal/applehealth"
)

// loadFixture parses the analyze fixture and runs the aggregator at a fixed
// "now" so windowed numbers are deterministic across machines and CI runs.
func loadFixture(t *testing.T) Report {
	t.Helper()
	f, err := os.Open("../../testdata/analyze_fixture.xml")
	if err != nil {
		t.Fatalf("open fixture: %v", err)
	}
	defer f.Close()

	sink := NewAnalyzerSink()
	if err := applehealth.Parse(context.Background(), f, sink); err != nil {
		t.Fatalf("parse: %v", err)
	}
	demo := Demographics{Age: 30, Sex: "M", HeightCM: 175, WeightKG: 70}
	now := time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC)
	return Build(sink, demo, now)
}

func approxEqual(a, b, tol float64) bool { return math.Abs(a-b) <= tol }

func TestSinkRecordCounts(t *testing.T) {
	f, err := os.Open("../../testdata/analyze_fixture.xml")
	if err != nil {
		t.Fatalf("open fixture: %v", err)
	}
	defer f.Close()

	sink := NewAnalyzerSink()
	if err := applehealth.Parse(context.Background(), f, sink); err != nil {
		t.Fatalf("parse: %v", err)
	}

	checks := []struct {
		name string
		got  int
		want int
	}{
		{"HRAll", len(sink.HRAll), 5},
		{"RHR", len(sink.RHR), 3},
		{"HRV", len(sink.HRV), 3},
		{"VO2Max", len(sink.VO2Max), 2},
		{"Workouts", len(sink.Workouts), 2},
		{"WorkoutHRAvg", len(sink.WorkoutHRAvg), 1},
		{"WorkoutKM", len(sink.WorkoutKM), 1},
		{"WorkoutKcal", len(sink.WorkoutKcal), 1},
		{"Summaries", len(sink.Summaries), 2},
		{"SleepEntries", len(sink.SleepEntries), 3},
		{"BPSys", len(sink.BPSys), 1},
		{"BPDia", len(sink.BPDia), 1},
		{"SpO2", len(sink.SpO2), 2},
		{"Weight", len(sink.Weight), 1},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, c.got, c.want)
		}
	}
}

func TestPredictedMaxHR(t *testing.T) {
	r := loadFixture(t)
	if !approxEqual(r.TanakaMax, 187.0, 0.1) { // 208 - 0.7*30
		t.Errorf("TanakaMax: got %v, want 187", r.TanakaMax)
	}
	if !approxEqual(r.FoxMax, 190.0, 0.1) {
		t.Errorf("FoxMax: got %v, want 190", r.FoxMax)
	}
}

func TestRHRAggregateAndKarvonen(t *testing.T) {
	r := loadFixture(t)
	// 3 RHR readings: 60, 62, 64 → avg 62
	if !approxEqual(r.RHRLast30Avg, 62.0, 0.01) {
		t.Errorf("RHRLast30Avg: got %v, want 62", r.RHRLast30Avg)
	}
	// HRR = 187 - 62 = 125
	if !approxEqual(r.HRR, 125.0, 0.5) {
		t.Errorf("HRR: got %v, want ~125", r.HRR)
	}
	// Karvonen 60% = 0.6*125 + 62 = 137
	if !approxEqual(r.Karvonen60, 137.0, 0.5) {
		t.Errorf("Karvonen60: got %v, want ~137", r.Karvonen60)
	}
	// Karvonen 80% = 0.8*125 + 62 = 162
	if !approxEqual(r.Karvonen80, 162.0, 0.5) {
		t.Errorf("Karvonen80: got %v, want ~162", r.Karvonen80)
	}
	if r.RHRPlacement == "" {
		t.Error("RHRPlacement should be non-empty for RHR=62 in M 26-35")
	}
}

func TestHRZonesAllTime(t *testing.T) {
	r := loadFixture(t)
	// HR samples 50, 60, 80, 130, 180 with Tanaka max 187 → percentages
	// 26.7, 32.0, 42.7, 69.5, 96.2 → below_Z1 ×3, Z2 ×1, Z5 ×1
	if r.HRZonesAllTime.N != 5 {
		t.Errorf("HRZonesAllTime.N: got %d, want 5", r.HRZonesAllTime.N)
	}
	if !approxEqual(r.HRZonesAllTime.BelowZ1, 60.0, 0.5) {
		t.Errorf("BelowZ1: got %v, want 60.0", r.HRZonesAllTime.BelowZ1)
	}
	if !approxEqual(r.HRZonesAllTime.Z2, 20.0, 0.5) {
		t.Errorf("Z2: got %v, want 20.0", r.HRZonesAllTime.Z2)
	}
	if !approxEqual(r.HRZonesAllTime.Z5, 20.0, 0.5) {
		t.Errorf("Z5: got %v, want 20.0", r.HRZonesAllTime.Z5)
	}
}

func TestVO2MaxLatestAndPlacement(t *testing.T) {
	r := loadFixture(t)
	if r.VO2MaxLatest != 42 {
		t.Errorf("VO2MaxLatest: got %v, want 42", r.VO2MaxLatest)
	}
	if r.VO2MaxLatestDate != "2024-05-01" {
		t.Errorf("VO2MaxLatestDate: got %v, want 2024-05-01", r.VO2MaxLatestDate)
	}
	if r.VO2MaxPlacement == "" {
		t.Error("VO2MaxPlacement should be non-empty for 42 in M 30-39")
	}
}

func TestBMIAndBMR(t *testing.T) {
	r := loadFixture(t)
	// BMI = 70 / 1.75^2 = 22.86
	if !approxEqual(r.BMI, 22.86, 0.01) {
		t.Errorf("BMI: got %v, want 22.86", r.BMI)
	}
	if r.BMICategory != "Normal" {
		t.Errorf("BMICategory: got %v, want Normal", r.BMICategory)
	}
	// Mifflin male: 10*70 + 6.25*175 - 5*30 + 5 = 700 + 1093.75 - 150 + 5 = 1648.75
	if !approxEqual(r.BMR, 1648.75, 0.5) {
		t.Errorf("BMR: got %v, want 1648.75", r.BMR)
	}
}

func TestStepsAggregation(t *testing.T) {
	r := loadFixture(t)
	// One day (2024-05-25) with 5000+3000=8000 steps
	var got float64
	for _, w := range r.Activity {
		if w.Window == "Last 30d" {
			got = w.DailySteps
		}
	}
	if !approxEqual(got, 8000.0, 1.0) {
		t.Errorf("Last 30d daily steps: got %v, want 8000", got)
	}
}

func TestSleepBreakdown(t *testing.T) {
	r := loadFixture(t)
	// 4h Core + 1h Deep + 2h REM = 7h total on the night ending 2024-05-26
	var night SleepWindow
	for _, s := range r.Sleep {
		if s.Window == "Last 30d" {
			night = s
			break
		}
	}
	if night.Nights != 1 {
		t.Errorf("Last 30d nights: got %d, want 1", night.Nights)
	}
	if !approxEqual(night.AvgHours, 7.0, 0.05) {
		t.Errorf("Last 30d avg hours: got %v, want 7.0", night.AvgHours)
	}
	// Stage breakdown: Core 4/7=57%, Deep 1/7=14%, REM 2/7=29%
	if !approxEqual(night.CorePct, 57.1, 0.5) {
		t.Errorf("CorePct: got %v, want ~57.1", night.CorePct)
	}
	if !approxEqual(night.DeepPct, 14.3, 0.5) {
		t.Errorf("DeepPct: got %v, want ~14.3", night.DeepPct)
	}
	if !approxEqual(night.REMPct, 28.6, 0.5) {
		t.Errorf("REMPct: got %v, want ~28.6", night.REMPct)
	}
}

func TestWorkoutsAggregate(t *testing.T) {
	r := loadFixture(t)
	if r.WorkoutsTotalCount != 2 {
		t.Errorf("WorkoutsTotalCount: got %d, want 2", r.WorkoutsTotalCount)
	}
	if !approxEqual(r.WorkoutsTotalHours, 50.0/60.0, 0.01) {
		t.Errorf("WorkoutsTotalHours: got %v, want %v", r.WorkoutsTotalHours, 50.0/60.0)
	}
	if r.WorkoutHRStats.N != 1 || !approxEqual(r.WorkoutHRStats.Avg, 150.0, 0.1) {
		t.Errorf("WorkoutHRStats avg: got %+v", r.WorkoutHRStats)
	}
	if r.WorkoutKMStats.N != 1 || !approxEqual(r.WorkoutKMStats.Avg, 5.2, 0.01) {
		t.Errorf("WorkoutKMStats avg: got %+v", r.WorkoutKMStats)
	}
}

func TestSpO2Counts(t *testing.T) {
	r := loadFixture(t)
	// 0.97→97 (>=95), 0.92→92 (<95, <95 means <95.0)
	if r.SpO2Below95 != 1 {
		t.Errorf("SpO2Below95: got %d, want 1", r.SpO2Below95)
	}
	if r.SpO2Below90 != 0 {
		t.Errorf("SpO2Below90: got %d, want 0", r.SpO2Below90)
	}
}

func TestRenderProducesMarkdown(t *testing.T) {
	r := loadFixture(t)
	out := Render(r)
	for _, want := range []string{
		"# Apple Health analysis — 2024-06-01",
		"## Cardiovascular",
		"## Body composition",
		"## Sleep",
		"## Workouts",
		"## Caveats",
		"Tanaka",
		"Karvonen",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("rendered output missing %q", want)
		}
	}
}
