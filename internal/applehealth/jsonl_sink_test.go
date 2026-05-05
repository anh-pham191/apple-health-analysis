package applehealth_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"strings"
	"testing"

	"health/internal/applehealth"
)

func TestJSONLSinkFlatShape(t *testing.T) {
	var buf bytes.Buffer
	sink := applehealth.NewJSONLSink(&buf)

	rec := applehealth.Record{
		Type:  "HKQuantityTypeIdentifierHeartRate",
		Unit:  "count/min",
		Value: "60",
	}
	if err := sink.EmitRecord(context.Background(), rec); err != nil {
		t.Fatal(err)
	}
	w := applehealth.Workout{
		WorkoutActivityType: "HKWorkoutActivityTypeRunning",
		Duration:            "10.0",
		DurationUnit:        "min",
	}
	if err := sink.EmitWorkout(context.Background(), w); err != nil {
		t.Fatal(err)
	}
	a := applehealth.ActivitySummary{
		DateComponents:         "2024-01-01",
		ActiveEnergyBurned:     "100",
		ActiveEnergyBurnedGoal: "200",
	}
	if err := sink.EmitActivitySummary(context.Background(), a); err != nil {
		t.Fatal(err)
	}

	lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("got %d lines, want 3:\n%s", len(lines), buf.String())
	}

	// Line 1: record. Type at top level, no nested "record" key.
	var m1 map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &m1); err != nil {
		t.Fatalf("line 0 unmarshal: %v", err)
	}
	if m1["kind"] != "record" {
		t.Errorf("line 0 kind: got %v, want record", m1["kind"])
	}
	if m1["type"] != "HKQuantityTypeIdentifierHeartRate" {
		t.Errorf("line 0 type (top-level): got %v", m1["type"])
	}
	if _, nested := m1["record"]; nested {
		t.Errorf("line 0 has nested 'record' key — payload should be flat")
	}

	// Line 2: workout. workoutActivityType at top level.
	var m2 map[string]any
	if err := json.Unmarshal([]byte(lines[1]), &m2); err != nil {
		t.Fatalf("line 1 unmarshal: %v", err)
	}
	if m2["kind"] != "workout" {
		t.Errorf("line 1 kind: got %v, want workout", m2["kind"])
	}
	if m2["workoutActivityType"] != "HKWorkoutActivityTypeRunning" {
		t.Errorf("line 1 workoutActivityType (top-level): got %v", m2["workoutActivityType"])
	}
	if _, nested := m2["workout"]; nested {
		t.Errorf("line 1 has nested 'workout' key — payload should be flat")
	}

	// Line 3: activitySummary.
	var m3 map[string]any
	if err := json.Unmarshal([]byte(lines[2]), &m3); err != nil {
		t.Fatalf("line 2 unmarshal: %v", err)
	}
	if m3["kind"] != "activitySummary" {
		t.Errorf("line 2 kind: got %v, want activitySummary", m3["kind"])
	}
	if m3["dateComponents"] != "2024-01-01" {
		t.Errorf("line 2 dateComponents (top-level): got %v", m3["dateComponents"])
	}
	if _, nested := m3["activitySummary"]; nested {
		t.Errorf("line 2 has nested 'activitySummary' key — payload should be flat")
	}
}

func TestJSONLSinkOmitemptyDropsZeroFields(t *testing.T) {
	var buf bytes.Buffer
	sink := applehealth.NewJSONLSink(&buf)

	// Only Type set; everything else zero — should be omitted.
	if err := sink.EmitRecord(context.Background(), applehealth.Record{Type: "X"}); err != nil {
		t.Fatal(err)
	}

	var m map[string]any
	if err := json.Unmarshal(bytes.TrimRight(buf.Bytes(), "\n"), &m); err != nil {
		t.Fatal(err)
	}
	if _, has := m["sourceName"]; has {
		t.Errorf("sourceName should be absent (omitempty), got %v", m["sourceName"])
	}
	if _, has := m["unit"]; has {
		t.Errorf("unit should be absent (omitempty), got %v", m["unit"])
	}
	if _, has := m["value"]; has {
		t.Errorf("value should be absent (omitempty), got %v", m["value"])
	}
	if m["type"] != "X" {
		t.Errorf("type: got %v, want X", m["type"])
	}
}

type shortWriter struct{}

func (shortWriter) Write([]byte) (int, error) { return 0, io.ErrShortWrite }

func TestJSONLSinkMetadataAndWorkoutStatisticFlatShape(t *testing.T) {
	var buf bytes.Buffer
	sink := applehealth.NewJSONLSink(&buf)

	m := applehealth.MetadataEvent{
		ParentKind:      "record",
		ParentStartDate: "2024-01-01 10:00:00 +1200",
		ParentType:      "HKQuantityTypeIdentifierHeartRate",
		Key:             "HKMetadataKeyHeartRateMotionContext",
		Value:           "1",
	}
	if err := sink.EmitMetadata(context.Background(), m); err != nil {
		t.Fatal(err)
	}
	w := applehealth.WorkoutStatisticEvent{
		WorkoutStartDate:    "2024-01-01 10:00:00 +1200",
		WorkoutActivityType: "HKWorkoutActivityTypeRunning",
		WorkoutStatistic: applehealth.WorkoutStatistic{
			Type: "HKQuantityTypeIdentifierActiveEnergyBurned",
			Sum:  "82.926",
			Unit: "Cal",
		},
	}
	if err := sink.EmitWorkoutStatistic(context.Background(), w); err != nil {
		t.Fatal(err)
	}

	lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("got %d lines, want 2:\n%s", len(lines), buf.String())
	}

	var meta map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &meta); err != nil {
		t.Fatalf("metadata unmarshal: %v", err)
	}
	if meta["kind"] != "metadata" {
		t.Errorf("metadata kind: got %v, want metadata", meta["kind"])
	}
	if meta["parentKind"] != "record" {
		t.Errorf("metadata parentKind: got %v, want record", meta["parentKind"])
	}
	if meta["key"] != "HKMetadataKeyHeartRateMotionContext" {
		t.Errorf("metadata key (top-level): got %v", meta["key"])
	}
	if meta["value"] != "1" {
		t.Errorf("metadata value (top-level): got %v", meta["value"])
	}
	if _, nested := meta["metadataEvent"]; nested {
		t.Errorf("metadata has nested 'metadataEvent' key — payload should be flat")
	}

	var stat map[string]any
	if err := json.Unmarshal([]byte(lines[1]), &stat); err != nil {
		t.Fatalf("workoutStatistic unmarshal: %v", err)
	}
	if stat["kind"] != "workoutStatistic" {
		t.Errorf("workoutStatistic kind: got %v, want workoutStatistic", stat["kind"])
	}
	if stat["workoutStartDate"] != "2024-01-01 10:00:00 +1200" {
		t.Errorf("workoutStatistic workoutStartDate (top-level): got %v", stat["workoutStartDate"])
	}
	if stat["type"] != "HKQuantityTypeIdentifierActiveEnergyBurned" {
		t.Errorf("workoutStatistic type (top-level): got %v", stat["type"])
	}
	if stat["sum"] != "82.926" {
		t.Errorf("workoutStatistic sum (top-level): got %v", stat["sum"])
	}
	if _, nested := stat["workoutStatistic"]; nested {
		t.Errorf("workoutStatistic has nested 'workoutStatistic' key — payload should be flat")
	}
	if _, nested := stat["workoutStatisticEvent"]; nested {
		t.Errorf("workoutStatistic has nested 'workoutStatisticEvent' key — payload should be flat")
	}
}

func TestJSONLSinkPropagatesWriterError(t *testing.T) {
	sink := applehealth.NewJSONLSink(shortWriter{})
	err := sink.EmitRecord(context.Background(), applehealth.Record{Type: "X"})
	if err == nil {
		t.Fatal("expected error from short writer, got nil")
	}
	if !strings.Contains(err.Error(), io.ErrShortWrite.Error()) {
		t.Fatalf("err: got %v, want it to mention %q", err, io.ErrShortWrite.Error())
	}
}
