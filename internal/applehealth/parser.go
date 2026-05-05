package applehealth

import (
	"context"
	"encoding/xml"
	"io"
)

func Parse(ctx context.Context, r io.Reader, sink Sink) error {
	dec := xml.NewDecoder(r)
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		tok, err := dec.Token()
		if err == io.EOF {
			return sink.Close()
		}
		if err != nil {
			return err
		}

		se, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}

		switch se.Name.Local {
		case "Record":
			var rec Record
			if err := dec.DecodeElement(&rec, &se); err != nil {
				return err
			}
			if err := sink.EmitRecord(ctx, rec); err != nil {
				return err
			}
		case "Workout":
			var w Workout
			if err := dec.DecodeElement(&w, &se); err != nil {
				return err
			}
			if err := sink.EmitWorkout(ctx, w); err != nil {
				return err
			}
		case "ActivitySummary":
			var a ActivitySummary
			if err := dec.DecodeElement(&a, &se); err != nil {
				return err
			}
			if err := sink.EmitActivitySummary(ctx, a); err != nil {
				return err
			}
		}
		// No default clause: do NOT call dec.Skip() for unhandled StartElements.
		// The root <HealthData> wraps every Record/Workout/ActivitySummary, so
		// Skip()ing it would consume the entire document and emit nothing.
		// Letting the loop fall through descends into children naturally; handled
		// kinds above already consume their own subtrees via DecodeElement.
	}
}
