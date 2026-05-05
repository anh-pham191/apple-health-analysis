package applehealth_test

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"health/internal/applehealth"
)

type countingSink struct {
	records, workouts, summaries int
}

func (c *countingSink) EmitRecord(context.Context, applehealth.Record) error {
	c.records++
	return nil
}

func (c *countingSink) EmitWorkout(context.Context, applehealth.Workout) error {
	c.workouts++
	return nil
}

func (c *countingSink) EmitActivitySummary(context.Context, applehealth.ActivitySummary) error {
	c.summaries++
	return nil
}

func (c *countingSink) Close() error { return nil }

func TestParseMinimalFixture(t *testing.T) {
	f, err := os.Open("../../testdata/minimal_export.xml")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	var sink countingSink
	if err := applehealth.Parse(context.Background(), f, &sink); err != nil {
		t.Fatal(err)
	}
	if sink.records != 1 || sink.workouts != 1 || sink.summaries != 1 {
		t.Fatalf("unexpected counts: records=%d workouts=%d summaries=%d (want 1/1/1)",
			sink.records, sink.workouts, sink.summaries)
	}
}

type firstRecordSink struct {
	Record applehealth.Record
	seen   bool
}

func (s *firstRecordSink) EmitRecord(_ context.Context, r applehealth.Record) error {
	if !s.seen {
		s.Record = r
		s.seen = true
	}
	return nil
}

func (s *firstRecordSink) EmitWorkout(context.Context, applehealth.Workout) error {
	return nil
}

func (s *firstRecordSink) EmitActivitySummary(context.Context, applehealth.ActivitySummary) error {
	return nil
}

func (s *firstRecordSink) Close() error { return nil }

func TestParseEmitsExpectedRecordFields(t *testing.T) {
	f, err := os.Open("../../testdata/realistic_export.xml")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	var sink firstRecordSink
	if err := applehealth.Parse(context.Background(), f, &sink); err != nil {
		t.Fatal(err)
	}
	if !sink.seen {
		t.Fatal("expected at least one Record to be emitted")
	}
	if sink.Record.Type != "HKQuantityTypeIdentifierHeartRate" {
		t.Fatalf("Type: got %q, want %q", sink.Record.Type, "HKQuantityTypeIdentifierHeartRate")
	}
	if sink.Record.Unit != "count/min" {
		t.Fatalf("Unit: got %q, want %q", sink.Record.Unit, "count/min")
	}
	if sink.Record.Value != "60" {
		t.Fatalf("Value: got %q, want %q", sink.Record.Value, "60")
	}
	if want := "<<HKDevice: 0x123>, name:Apple Watch>"; sink.Record.Device != want {
		t.Fatalf("Device: got %q, want %q", sink.Record.Device, want)
	}
}

// TestParseRealisticFixture verifies that Correlation's nested <Record> is
// skipped (Apple's DTD says nested Records also appear as top-level Records,
// so descending into Correlation would double-emit). The fixture has 2
// top-level Records plus 1 inside a Correlation — we should see 2.
func TestParseRealisticFixture(t *testing.T) {
	f, err := os.Open("../../testdata/realistic_export.xml")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	var sink countingSink
	if err := applehealth.Parse(context.Background(), f, &sink); err != nil {
		t.Fatal(err)
	}
	if sink.records != 2 {
		t.Fatalf("records: got %d, want 2 (Correlation child must be skipped)", sink.records)
	}
	if sink.workouts != 1 {
		t.Fatalf("workouts: got %d, want 1", sink.workouts)
	}
	if sink.summaries != 1 {
		t.Fatalf("summaries: got %d, want 1", sink.summaries)
	}
}

func TestParseHandlesDOCTYPEAndComments(t *testing.T) {
	const doc = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE HealthData [
<!ELEMENT HealthData (Record*)>
<!ATTLIST HealthData locale CDATA #IMPLIED>
]>
<!-- pre-root comment -->
<HealthData locale="en_NZ">
  <!-- inside-root comment -->
  <Record type="HKQuantityTypeIdentifierHeartRate" unit="count/min" value="60"/>
</HealthData>`

	var sink countingSink
	if err := applehealth.Parse(context.Background(), strings.NewReader(doc), &sink); err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	if sink.records != 1 {
		t.Fatalf("records: got %d, want 1", sink.records)
	}
}

// cancelOnFirstRecordSink cancels its captured ctx the first time EmitRecord
// is called, then continues to count subsequent (which should not happen).
type cancelOnFirstRecordSink struct {
	cancel func()
	count  int
}

func (s *cancelOnFirstRecordSink) EmitRecord(context.Context, applehealth.Record) error {
	s.count++
	if s.cancel != nil {
		s.cancel()
	}
	return nil
}
func (s *cancelOnFirstRecordSink) EmitWorkout(context.Context, applehealth.Workout) error {
	return nil
}
func (s *cancelOnFirstRecordSink) EmitActivitySummary(context.Context, applehealth.ActivitySummary) error {
	return nil
}
func (s *cancelOnFirstRecordSink) Close() error { return nil }

func TestParseRespectsContextCancellation(t *testing.T) {
	t.Run("cancelled before parse", func(t *testing.T) {
		f, err := os.Open("../../testdata/realistic_export.xml")
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		var sink countingSink
		err = applehealth.Parse(ctx, f, &sink)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("err: got %v, want context.Canceled", err)
		}
		if sink.records != 0 || sink.workouts != 0 || sink.summaries != 0 {
			t.Fatalf("expected zero emits when ctx pre-cancelled, got r=%d w=%d s=%d",
				sink.records, sink.workouts, sink.summaries)
		}
	})

	t.Run("cancelled after first record", func(t *testing.T) {
		f, err := os.Open("../../testdata/realistic_export.xml")
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		sink := &cancelOnFirstRecordSink{cancel: cancel}
		err = applehealth.Parse(ctx, f, sink)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("err: got %v, want context.Canceled", err)
		}
		if sink.count != 1 {
			t.Fatalf("emit count: got %d, want exactly 1", sink.count)
		}
	})
}

type erroringSink struct {
	emitted int
	err     error
}

func (s *erroringSink) EmitRecord(context.Context, applehealth.Record) error {
	s.emitted++
	return s.err
}
func (s *erroringSink) EmitWorkout(context.Context, applehealth.Workout) error         { return nil }
func (s *erroringSink) EmitActivitySummary(context.Context, applehealth.ActivitySummary) error { return nil }
func (s *erroringSink) Close() error                                                   { return nil }

func TestParseSurfacesSinkError(t *testing.T) {
	f, err := os.Open("../../testdata/realistic_export.xml")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	boom := errors.New("boom")
	sink := &erroringSink{err: boom}
	err = applehealth.Parse(context.Background(), f, sink)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, boom) && !strings.Contains(err.Error(), "boom") {
		t.Fatalf("err: got %v, want it to wrap or contain %q", err, "boom")
	}
	if sink.emitted != 1 {
		t.Fatalf("emitted: got %d, want exactly 1 (parser must stop on first sink error)", sink.emitted)
	}
}

type firstWorkoutSink struct {
	Workout applehealth.Workout
	seen    bool
}

func (s *firstWorkoutSink) EmitRecord(context.Context, applehealth.Record) error { return nil }
func (s *firstWorkoutSink) EmitWorkout(_ context.Context, w applehealth.Workout) error {
	if !s.seen {
		s.Workout = w
		s.seen = true
	}
	return nil
}
func (s *firstWorkoutSink) EmitActivitySummary(context.Context, applehealth.ActivitySummary) error {
	return nil
}
func (s *firstWorkoutSink) Close() error { return nil }

func TestParseEmitsExpectedWorkoutFields(t *testing.T) {
	f, err := os.Open("../../testdata/realistic_export.xml")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	sink := &firstWorkoutSink{}
	if err := applehealth.Parse(context.Background(), f, sink); err != nil {
		t.Fatal(err)
	}
	if !sink.seen {
		t.Fatal("expected at least one Workout to be emitted")
	}
	if sink.Workout.WorkoutActivityType != "HKWorkoutActivityTypeRunning" {
		t.Fatalf("WorkoutActivityType: got %q, want HKWorkoutActivityTypeRunning",
			sink.Workout.WorkoutActivityType)
	}
	if sink.Workout.Duration != "10.0" {
		t.Fatalf("Duration: got %q, want 10.0", sink.Workout.Duration)
	}
	if sink.Workout.DurationUnit != "min" {
		t.Fatalf("DurationUnit: got %q, want min", sink.Workout.DurationUnit)
	}
	if sink.Workout.TotalDistance != "1.5" {
		t.Fatalf("TotalDistance: got %q, want 1.5", sink.Workout.TotalDistance)
	}
	if sink.Workout.TotalDistanceUnit != "km" {
		t.Fatalf("TotalDistanceUnit: got %q, want km", sink.Workout.TotalDistanceUnit)
	}
	if sink.Workout.TotalEnergyBurned != "85" {
		t.Fatalf("TotalEnergyBurned: got %q, want 85", sink.Workout.TotalEnergyBurned)
	}
	if sink.Workout.TotalEnergyBurnedUnit != "kcal" {
		t.Fatalf("TotalEnergyBurnedUnit: got %q, want kcal", sink.Workout.TotalEnergyBurnedUnit)
	}
	if want := "<<HKDevice: 0x123>, name:Apple Watch>"; sink.Workout.Device != want {
		t.Fatalf("Device: got %q, want %q", sink.Workout.Device, want)
	}
}

type firstActivitySummarySink struct {
	Summary applehealth.ActivitySummary
	seen    bool
}

func (s *firstActivitySummarySink) EmitRecord(context.Context, applehealth.Record) error { return nil }
func (s *firstActivitySummarySink) EmitWorkout(context.Context, applehealth.Workout) error {
	return nil
}
func (s *firstActivitySummarySink) EmitActivitySummary(_ context.Context, a applehealth.ActivitySummary) error {
	if !s.seen {
		s.Summary = a
		s.seen = true
	}
	return nil
}
func (s *firstActivitySummarySink) Close() error { return nil }

func TestParseEmitsExpectedActivitySummaryFields(t *testing.T) {
	f, err := os.Open("../../testdata/realistic_export.xml")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	sink := &firstActivitySummarySink{}
	if err := applehealth.Parse(context.Background(), f, sink); err != nil {
		t.Fatal(err)
	}
	if !sink.seen {
		t.Fatal("expected at least one ActivitySummary to be emitted")
	}
	if sink.Summary.DateComponents != "2024-01-01" {
		t.Fatalf("DateComponents: got %q, want 2024-01-01", sink.Summary.DateComponents)
	}
	if sink.Summary.ActiveEnergyBurned != "100" {
		t.Fatalf("ActiveEnergyBurned: got %q, want 100", sink.Summary.ActiveEnergyBurned)
	}
	if sink.Summary.ActiveEnergyBurnedGoal != "200" {
		t.Fatalf("ActiveEnergyBurnedGoal: got %q, want 200", sink.Summary.ActiveEnergyBurnedGoal)
	}
	if sink.Summary.ActiveEnergyBurnedUnit != "kcal" {
		t.Fatalf("ActiveEnergyBurnedUnit: got %q, want kcal", sink.Summary.ActiveEnergyBurnedUnit)
	}
	if sink.Summary.AppleMoveTime != "35" {
		t.Fatalf("AppleMoveTime: got %q, want 35", sink.Summary.AppleMoveTime)
	}
	if sink.Summary.AppleMoveTimeGoal != "60" {
		t.Fatalf("AppleMoveTimeGoal: got %q, want 60", sink.Summary.AppleMoveTimeGoal)
	}
	if sink.Summary.AppleExerciseTime != "20" {
		t.Fatalf("AppleExerciseTime: got %q, want 20", sink.Summary.AppleExerciseTime)
	}
	if sink.Summary.AppleExerciseTimeGoal != "30" {
		t.Fatalf("AppleExerciseTimeGoal: got %q, want 30", sink.Summary.AppleExerciseTimeGoal)
	}
	if sink.Summary.AppleStandHours != "9" {
		t.Fatalf("AppleStandHours: got %q, want 9", sink.Summary.AppleStandHours)
	}
	if sink.Summary.AppleStandHoursGoal != "12" {
		t.Fatalf("AppleStandHoursGoal: got %q, want 12", sink.Summary.AppleStandHoursGoal)
	}
}

// TestParseEmptyInput documents that Go's xml.Decoder treats an empty input
// as graceful EOF — Parse returns nil (sink.Close()), no error.
func TestParseEmptyInput(t *testing.T) {
	var sink countingSink
	err := applehealth.Parse(context.Background(), strings.NewReader(""), &sink)
	if err != nil {
		t.Fatalf("err: got %v, want nil (Go stdlib treats empty input as EOF)", err)
	}
	if sink.records != 0 || sink.workouts != 0 || sink.summaries != 0 {
		t.Fatalf("expected zero emits on empty input, got r=%d w=%d s=%d",
			sink.records, sink.workouts, sink.summaries)
	}
}
