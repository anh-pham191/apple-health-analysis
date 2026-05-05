package applehealth

import (
	"context"
	"encoding/json"
	"io"
)

type JSONLSink struct {
	enc *json.Encoder
}

func NewJSONLSink(w io.Writer) *JSONLSink {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return &JSONLSink{enc: enc}
}

// Embedded payloads keep JSON fields flat alongside "kind".
type recordEnvelope struct {
	Kind string `json:"kind"`
	Record
}

type workoutEnvelope struct {
	Kind string `json:"kind"`
	Workout
}

type activitySummaryEnvelope struct {
	Kind string `json:"kind"`
	ActivitySummary
}

func (s *JSONLSink) EmitRecord(_ context.Context, r Record) error {
	return s.enc.Encode(recordEnvelope{Kind: "record", Record: r})
}

func (s *JSONLSink) EmitWorkout(_ context.Context, w Workout) error {
	return s.enc.Encode(workoutEnvelope{Kind: "workout", Workout: w})
}

func (s *JSONLSink) EmitActivitySummary(_ context.Context, a ActivitySummary) error {
	return s.enc.Encode(activitySummaryEnvelope{Kind: "activitySummary", ActivitySummary: a})
}

func (s *JSONLSink) Close() error { return nil }
