package applehealth

import "context"

type Sink interface {
	EmitRecord(ctx context.Context, r Record) error
	EmitWorkout(ctx context.Context, w Workout) error
	EmitActivitySummary(ctx context.Context, a ActivitySummary) error
	Close() error
}
