# Apple Health Export — Go Parser Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `superpowers:subagent-driven-development` (recommended) or `superpowers:executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Ship a small, idiomatic Go CLI that streams `export.xml` from an Apple Health export and emits agent-friendly line-delimited JSON (and optional filtered outputs), with tests on fixtures and an `AGENTS.md` handoff so downstream agents work from normalized data instead of a 500MB+ XML file.

**Architecture:** Use `encoding/xml` with a streaming decoder (`xml.Decoder`) and `Token()`/`DecodeElement` so memory stays bounded regardless of export size. Parse only the element kinds we care about (`Record`, `Workout`, `ActivitySummary`, and optionally `WorkoutRoute` references); map attributes into small structs; write JSON objects one per line to `stdout` or to partition files. Follow [toolbox Go philosophy](../../../../../src/toolbox/knowledge/philosophy/go-development.md): explicit errors, table-driven tests, no clever globals. Follow [agentic development](../../../../../src/toolbox/knowledge/philosophy/agentic-development.md): document CLI contract, output schema, privacy hazards, and verification commands so humans and agents can validate behavior.

**Tech Stack:** Go 1.22+ (or current stable), standard library only for v1 (`encoding/xml`, `encoding/json`, `flag`, `io`, `os`).

**Toolbox alignment (non-code):**

| Principle | How this project applies it |
|-----------|-----------------------------|
| Idiomatic / concise | Small packages, `Parse(ctx, r, sink)` style API, functional options only if a second sink appears |
| Testable | Parser takes `io.Reader`, sinks implement an interface; fixtures are tiny XML fragments |
| Agentic provenance | `AGENTS.md` lists commands, output fields, and what *not* to commit (raw export) |
| Planning vs implementation | This document lives in-repo; optional ADR only if you add a second output format (Parquet, DB) |

---

## File map (target layout)

| Path | Responsibility |
|------|----------------|
| `go.mod` | Module path e.g. `github.com/<you>/apple-health-analysis` or `health` (match your Git remote when known) |
| `cmd/healthparse/main.go` | CLI: flags, open input, run parser, flush sinks |
| `internal/applehealth/parser.go` | Streaming token loop, dispatch by element local name |
| `internal/applehealth/types.go` | Structs for `Record`, `Workout`, `ActivitySummary` (attribute tags match Apple XML) |
| `internal/applehealth/sink.go` | `Sink` interface: `Record`, `Workout`, `ActivitySummary`, `Close error` |
| `internal/applehealth/jsonl_sink.go` | Writes NDJSON to `io.Writer`; optional prefix `{"kind":"record",...}` |
| `internal/applehealth/parser_test.go` | Golden tests with embedded or `testdata/*.xml` |
| `testdata/minimal_export.xml` | Tiny synthetic export (dozens of lines) covering one Record, one Workout, one ActivitySummary |
| `AGENTS.md` | Agent/human handoff: usage, schema, privacy, verification |
| `README.md` | Human-oriented quickstart (build, run, test) |

---

## Output contract (v1)

Each line is one JSON object. Recommended envelope:

```json
{"kind":"record","type":"HKQuantityTypeIdentifierHeartRate","unit":"count/min","value":"72","startDate":"2023-07-27 20:56:35 +1200","endDate":"2023-07-27 20:56:35 +1200","sourceName":"…","sourceVersion":"…","creationDate":"…"}
{"kind":"workout","workoutActivityType":"HKWorkoutActivityTypeRunning","duration":"…","…":""}
{"kind":"activitySummary","dateComponents":"2026-05-04","…":""}
```

**Design decision (traceable):** Flatten attributes to JSON keys matching XML attribute names where possible so agents can grep/filter without a second mapping layer. If you rename fields (e.g. camelCase), document the mapping in `AGENTS.md` and keep it stable across releases.

**Privacy / integrity:** The export contains health and identifying metadata. Document in `AGENTS.md` that raw `apple_health_export/` must not be committed; parsed JSON may still be sensitive—treat output files like PHI for local analysis.

---

### Task 1: Module bootstrap and `testdata` fixture

**Files:**

- Create: `go.mod`
- Create: `testdata/minimal_export.xml`
- Create: `README.md` (short)

- [ ] **Step 1: Initialize module**

Run from repo root (`<repo-root>`):

```bash
go mod init health
```

(Replace module path when you publish; `go mod init example.com/healthparse` is fine for local-only.)

- [ ] **Step 2: Add minimal XML fixture**

Create `testdata/minimal_export.xml` with a root matching Apple’s export (strip namespaces in fixture if you use local-name matching only—see Task 3). Example structure (adjust namespace to match real `export.xml` opening tag—you can copy the first line from your real file):

```xml
<?xml version="1.0" encoding="UTF-8"?>
<HealthData locale="en_NZ">
  <ExportDate value="2026-05-05 15:00:00 +1200"/>
  <Record type="HKQuantityTypeIdentifierHeartRate" sourceName="Test" sourceVersion="1" unit="count/min"
    creationDate="2024-01-01 10:00:00 +1200" startDate="2024-01-01 10:00:00 +1200" endDate="2024-01-01 10:00:00 +1200" value="60"/>
  <Workout workoutActivityType="HKWorkoutActivityTypeRunning" duration="10.0" durationUnit="min"
    sourceName="Test" sourceVersion="1" creationDate="2024-01-01 10:00:00 +1200"
    startDate="2024-01-01 10:00:00 +1200" endDate="2024-01-01 10:15:00 +1200"/>
  <ActivitySummary dateComponents="2024-01-01" activeEnergyBurned="100" activeEnergyBurnedGoal="200"/>
</HealthData>
```

- [ ] **Step 3: Commit**

```bash
git add go.mod testdata/minimal_export.xml README.md
git commit -m "chore: bootstrap Go module and Apple Health test fixture"
```

---

### Task 2: Types matching Apple XML attributes

**Files:**

- Create: `internal/applehealth/types.go`

- [ ] **Step 1: Define structs with `xml` tags**

Use attribute binding; Apple uses `type`, `value`, date strings, etc. Example (complete enough for v1—extend when you encounter optional attributes in the wild):

```go
package applehealth

type Record struct {
	Type          string `json:"type" xml:"type,attr"`
	SourceName    string `json:"sourceName,omitempty" xml:"sourceName,attr"`
	SourceVersion string `json:"sourceVersion,omitempty" xml:"sourceVersion,attr"`
	Unit          string `json:"unit,omitempty" xml:"unit,attr"`
	CreationDate  string `json:"creationDate,omitempty" xml:"creationDate,attr"`
	StartDate     string `json:"startDate,omitempty" xml:"startDate,attr"`
	EndDate       string `json:"endDate,omitempty" xml:"endDate,attr"`
	Value         string `json:"value,omitempty" xml:"value,attr"`
}

type Workout struct {
	WorkoutActivityType string `json:"workoutActivityType" xml:"workoutActivityType,attr"`
	Duration            string `json:"duration,omitempty" xml:"duration,attr"`
	DurationUnit        string `json:"durationUnit,omitempty" xml:"durationUnit,attr"`
	SourceName          string `json:"sourceName,omitempty" xml:"sourceName,attr"`
	SourceVersion       string `json:"sourceVersion,omitempty" xml:"sourceVersion,attr"`
	CreationDate        string `json:"creationDate,omitempty" xml:"creationDate,attr"`
	StartDate           string `json:"startDate,omitempty" xml:"startDate,attr"`
	EndDate             string `json:"endDate,omitempty" xml:"endDate,attr"`
}

type ActivitySummary struct {
	DateComponents string `json:"dateComponents,omitempty" xml:"dateComponents,attr"`
	// Add other summary attributes as needed when validating against real export
}
```

- [ ] **Step 2: Run compile check**

```bash
go build ./...
```

Expected: success (packages may be incomplete until parser exists).

- [ ] **Step 3: Commit**

```bash
git add internal/applehealth/types.go
git commit -m "feat(applehealth): add XML attribute structs for Record, Workout, ActivitySummary"
```

---

### Task 3: Sink interface and JSONL sink

**Files:**

- Create: `internal/applehealth/sink.go`
- Create: `internal/applehealth/jsonl_sink.go`

- [ ] **Step 1: Write the interface and JSONL implementation**

```go
// sink.go
package applehealth

import "context"

type Sink interface {
	EmitRecord(ctx context.Context, r Record) error
	EmitWorkout(ctx context.Context, w Workout) error
	EmitActivitySummary(ctx context.Context, a ActivitySummary) error
	Close() error
}
```

```go
// jsonl_sink.go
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

type envelope struct {
	Kind string `json:"kind"`
	Record
	Workout
	ActivitySummary
}

func (s *JSONLSink) EmitRecord(_ context.Context, r Record) error {
	return s.enc.Encode(envelope{Kind: "record", Record: r})
}

func (s *JSONLSink) EmitWorkout(_ context.Context, w Workout) error {
	return s.enc.Encode(envelope{Kind: "workout", Workout: w})
}

func (s *JSONLSink) EmitActivitySummary(_ context.Context, a ActivitySummary) error {
	return s.enc.Encode(envelope{Kind: "activitySummary", ActivitySummary: a})
}

func (s *JSONLSink) Close() error { return nil }
```

**Note:** The nested struct approach above emits zero-valued unused branches; for cleaner JSON, prefer three explicit wrapper structs or a `map[string]any` builder in implementation—task for refactor after tests fail on noise. Alternative minimal approach:

```go
func (s *JSONLSink) EmitRecord(_ context.Context, r Record) error {
	return s.enc.Encode(map[string]any{"kind": "record", "record": r})
}
```

Pick one style in implementation and keep `AGENTS.md` in sync.

- [ ] **Step 2: Commit**

```bash
git add internal/applehealth/sink.go internal/applehealth/jsonl_sink.go
git commit -m "feat(applehealth): add JSONL sink for streamed export objects"
```

---

### Task 4: Streaming parser (core)

**Files:**

- Create: `internal/applehealth/parser.go`

- [ ] **Step 1: Implement parser with local-name matching**

Apple’s export uses a default namespace; element names in tokens may appear as `Record` or as `{uri}Record`. Use `xml.Decoder` and compare `spaceLocal` via `xml.Name.Space` / `xml.Name.Local`, or use `Decoder.CharsetReader` if needed. Pattern:

```go
package applehealth

import (
	"context"
	"encoding/xml"
	"io"
)

func Parse(ctx context.Context, r io.Reader, sink Sink) error {
	dec := xml.NewDecoder(r)
	for {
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
		switch localName(se.Name) {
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
		default:
			// skip subtree without loading into memory: use Decoder.Skip?
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
	}
}

func localName(n xml.Name) string {
	return n.Local
}
```

**Critical implementation detail:** For elements you do **not** handle, you must skip inner content or the decoder will mis-align. Replace the `default` branch with:

```go
default:
	if err := dec.Skip(); err != nil {
		return err
	}
```

Verify against Go docs: `Skip()` advances past the current element’s subtree.

- [ ] **Step 2: Commit**

```bash
git add internal/applehealth/parser.go
git commit -m "feat(applehealth): stream-parse export.xml into Sink"
```

---

### Task 5: Parser test (TDD-style golden behavior)

**Files:**

- Create: `internal/applehealth/parser_test.go`

- [ ] **Step 1: Write failing test that counts emitted kinds**

```go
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
		t.Fatalf("got records=%d workouts=%d summaries=%d", sink.records, sink.workouts, sink.summaries)
	}
}
```

Adjust import path `health/internal/applehealth` to match your `go.mod` module path.

- [ ] **Step 2: Run test**

```bash
go test ./internal/applehealth/ -v -count=1
```

Expected: PASS once `Skip()` and namespaces are correct; if FAIL, fix fixture root namespace or parser until PASS.

- [ ] **Step 3: Commit**

```bash
git add internal/applehealth/parser_test.go
git commit -m "test(applehealth): cover minimal export fixture"
```

---

### Task 6: CLI `cmd/healthparse`

**Files:**

- Create: `cmd/healthparse/main.go`

- [ ] **Step 1: Wire flags and stdin/default path**

```go
package main

import (
	"context"
	"flag"
	"log"
	"os"

	"health/internal/applehealth"
)

func main() {
	input := flag.String("input", "apple_health_export/export.xml", "path to export.xml")
	flag.Parse()
	f, err := os.Open(*input)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	sink := applehealth.NewJSONLSink(os.Stdout)
	if err := applehealth.Parse(context.Background(), f, sink); err != nil {
		log.Fatal(err)
	}
}
```

- [ ] **Step 2: Build and smoke-test on fixture**

```bash
go run ./cmd/healthparse -input testdata/minimal_export.xml | head -n 5
```

Expected: three JSON lines (or more if envelope adds nesting).

- [ ] **Step 3: Commit**

```bash
git add cmd/healthparse/main.go
git commit -m "feat(cmd): add healthparse CLI for JSONL export"
```

---

### Task 7: `AGENTS.md` and README verification section

**Files:**

- Create: `AGENTS.md`
- Modify: `README.md`

- [ ] **Step 1: Document agent contract**

`AGENTS.md` should include:

- **Inputs:** Path to `export.xml`; optional future flags (`-types HeartRate,StepCount` filter).
- **Outputs:** NDJSON schema keys; example lines.
- **Verification:** `go test ./...`, `go run ./cmd/healthparse -input testdata/minimal_export.xml | wc -l`
- **Privacy:** Do not commit `apple_health_export/`; parsed output may contain PII/health data.
- **Toolbox reference:** Point maintainers to `go-development.md` for style when extending.

- [ ] **Step 2: README quickstart**

Three commands: build, test, run on real export with output redirected to file.

- [ ] **Step 3: Commit**

```bash
git add AGENTS.md README.md
git commit -m "docs: add agent handoff and verification for healthparse"
```

---

## Future extensions (YAGNI until needed)

| Extension | Trigger |
|-----------|---------|
| Filter by `HKQuantityTypeIdentifier*` | Agent only needs heart rate / sleep |
| Separate files per `kind` | Output files larger than comfortable for single grep |
| GPX / ECG sidecars | Separate small parsers; keep XML export as primary |
| Parquet / SQLite | Second sink implementation behind same interface |

---

## Self-review

**Spec coverage:** Streaming parse, JSONL for agents, tests, CLI, documented handoff — all mapped to tasks.

**Placeholder scan:** No TBD steps; namespace/fixture note calls out copying real root from export.

**Consistency:** Module import `health/...` must match `go.mod` — adjust once in Task 1 and grep-replace in snippets.

---

## Execution choice

**Plan complete** at `docs/superpowers/plans/2026-05-05-apple-health-go-parser.md`.

**1. Subagent-driven (recommended)** — Fresh subagent per task, review between tasks.

**2. Inline execution** — Run tasks in this session with `executing-plans` checkpoints.

Which approach do you want for implementation?
