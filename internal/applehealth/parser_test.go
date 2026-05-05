package applehealth_test

import (
	"context"
	"os"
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
	f, err := os.Open("../../testdata/minimal_export.xml")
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
}
