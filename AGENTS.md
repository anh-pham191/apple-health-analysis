# AGENTS.md

Handoff contract for downstream humans and agents working with `healthparse` and `healthanalyze`.

## Two binaries

- **`cmd/healthparse`** — streams XML to NDJSON on stdout. Use for raw-record consumers (jq pipelines, ad-hoc queries, downstream ETL).
- **`cmd/healthanalyze`** — streams XML and prints a personalized markdown report to stdout. Use when the consumer wants a finished aggregate report rather than rows. Demographics come from flags or env vars (`HEALTH_AGE`, `HEALTH_SEX`, `HEALTH_HEIGHT_CM`, `HEALTH_WEIGHT_KG`); copy `.env.example` to `.env` for local use. Required: age, sex, height. Optional: weight (falls back to latest BodyMass), `-format md|json`, `-now YYYY-MM-DD` (for deterministic test runs).

The rest of this document describes `healthparse` (the NDJSON contract). For the analyzer's contract, see `## Analyzer` near the end.

## Purpose

`healthparse` streams an Apple Health `export.xml` into NDJSON so downstream tools and agents can work on grep-friendly normalized data instead of a single 500MB+ XML blob. The parser uses `encoding/xml` in streaming mode (`xml.Decoder` + `Token`/`DecodeElement`/`Skip`) so memory stays bounded regardless of input size, and writes one JSON object per line to stdout.

## Inputs

- Flag: `-input <path>` (default `apple_health_export/export.xml`).
- Stdin is not supported in v1; pass a file path.
- The real Apple export is typically several hundred MB; expect the run to take a moment. There is no progress bar.

## Outputs

NDJSON to stdout, one JSON object per line. Five `kind` values are emitted:

- `record` — one per `<Record>` element
- `workout` — one per `<Workout>` element
- `activitySummary` — one per `<ActivitySummary>` element
- `metadata` — one per `<MetadataEntry>` child of a `<Record>` or `<Workout>`
- `workoutStatistic` — one per `<WorkoutStatistics>` child of a `<Workout>`

Verified example line (from `testdata/minimal_export.xml`):

```
{"kind":"record","type":"HKQuantityTypeIdentifierHeartRate","sourceName":"Test","sourceVersion":"1","unit":"count/min","creationDate":"2024-01-01 10:00:00 +1200","startDate":"2024-01-01 10:00:00 +1200","endDate":"2024-01-01 10:00:00 +1200","value":"60"}
```

### Shape

The shape is **flat**: `kind` and the payload fields live at the top level of the same object (the implementation uses three wrapper envelopes that embed the per-kind struct). There is no nested `record:` / `workout:` object.

### Field names

Field names are camelCase and match the attribute names Apple emits in the XML:

- Common (Record + Workout): `type` / `workoutActivityType`, `sourceName`, `sourceVersion`, `device`, `creationDate`, `startDate`, `endDate`
- Record: `unit`, `value`
- Workout: `duration`, `durationUnit`, `totalDistance`, `totalDistanceUnit`, `totalEnergyBurned`, `totalEnergyBurnedUnit`
- ActivitySummary: `dateComponents`, `activeEnergyBurned`, `activeEnergyBurnedGoal`, `activeEnergyBurnedUnit`, `appleMoveTime`, `appleMoveTimeGoal`, `appleExerciseTime`, `appleExerciseTimeGoal`, `appleStandHours`, `appleStandHoursGoal`
- metadata: `parentKind` (`record` or `workout`), `parentStartDate`, `parentType` (records only), `key`, `value`
- workoutStatistic: `workoutStartDate`, `workoutActivityType`, `type`, `startDate`, `endDate`, `average`, `minimum`, `maximum`, `sum`, `unit`

Fields tagged `omitempty` are dropped when the source attribute is missing — they will not appear on that line at all. Do not assume every field is present on every line; filter defensively.

### Joining children to parents

`metadata` and `workoutStatistic` lines are flat NDJSON like everything else; they carry FK-style fields so consumers can reattach them to their parent without nested objects:

- `metadata` carries `parentKind` + `parentStartDate`. For records it also carries `parentType` (the HKType identifier of the parent Record), so you can filter "metadata for HR readings only" without joining first. Workout metadata omits `parentType` — workouts join via `parentStartDate` against `workoutStartDate`.
- `workoutStatistic` carries `workoutStartDate` + `workoutActivityType`, both copied verbatim from the parent `<Workout>`.

Example — extract per-workout total km:

```
jq -c 'select(.kind=="workoutStatistic" and .type=="HKQuantityTypeIdentifierDistanceWalkingRunning") | {workoutStartDate, sum, unit}' /tmp/health.ndjson
```

### Gotchas

- **All `value` / numeric fields are strings.** The XML attributes come through as opaque CDATA, so `sum`, `value`, `average`, etc. are all JSON strings. Use `| tonumber` in jq when arithmetic is needed.
- **Date format is `"YYYY-MM-DD HH:MM:SS ±HHMM"` (space-separated, not RFC3339).** Apple uses a single space between date and time and no `T`. Slice `.startDate[0:10]` to get the calendar date as a key.

## Verification

Run from repo root:

```
go test ./... -count=1
go run ./cmd/healthparse -input testdata/minimal_export.xml | wc -l   # expect 3
go run ./cmd/healthparse -input testdata/minimal_export.xml | head -1 # expect a record line
```

For real-export verification (writes to `/tmp` to keep parsed PHI out of the repo):

```
go run ./cmd/healthparse > /tmp/health.ndjson
wc -l /tmp/health.ndjson
jq -c '.kind' /tmp/health.ndjson | sort | uniq -c
```

`jq` is optional. A pure-grep equivalent:

```
grep -c '"kind":"record"' /tmp/health.ndjson
grep -c '"kind":"workout"' /tmp/health.ndjson
grep -c '"kind":"activitySummary"' /tmp/health.ndjson
```

## Privacy / integrity

The Apple Health export is health and identifying data. Three rules:

1. `apple_health_export/` MUST NOT be committed. It is already listed in `.gitignore`; do not remove that entry.
2. Parsed NDJSON output is still sensitive. `sourceName` can include device names, and timestamps reveal behavioral patterns. Treat output files as PHI: write them to `/tmp` or another directory excluded from cloud sync and backup.
3. Do not paste output (raw lines, screenshots, or examples) into shared chats, issue trackers, or pastebins without redaction. The synthetic fixture in `testdata/minimal_export.xml` is safe to share.

## Extending the parser

To handle a new XML element kind:

1. Add a new method to the `Sink` interface in `internal/applehealth/sink.go` (e.g. `EmitWorkoutRoute`).
2. Add the corresponding struct with `xml:",attr"` tags in `internal/applehealth/types.go`.
3. Add a `case` in the parser switch in `internal/applehealth/parser.go` and an envelope wrapper in `internal/applehealth/jsonl_sink.go`.
4. Extend `testdata/minimal_export.xml` and `parser_test.go` to cover it.

To add a new output format (SQLite, Parquet, partitioned files): implement the `Sink` interface in a new file under `internal/applehealth/` and wire it into `cmd/healthparse/main.go` behind a CLI flag.

See `docs/superpowers/plans/2026-05-05-apple-health-go-parser.md`, "Future extensions" table, for the YAGNI list and triggers.

## What NOT to commit

- `apple_health_export/` (the raw export directory)
- Any `*.ndjson` produced by running the CLI on real data
- ECG CSV sidecars and GPX route files from the export
- Screenshots or pasted lines containing real values

The fixtures `testdata/minimal_export.xml` (parser) and `testdata/analyze_fixture.xml` (analyzer) are synthetic and safe to commit.

## Analyzer

`healthanalyze` reuses the same `applehealth.Sink` interface and parser. Its sink (`internal/healthanalyze/AnalyzerSink`) accumulates per-metric event slices in memory; at end-of-stream `healthanalyze.Build(sink, demo, now)` produces a `Report` struct, and `healthanalyze.Render(report)` serializes it to markdown.

### Inputs

```
healthanalyze -input <path> [-age <int>] [-sex <M|F>] [-height-cm <float>] [-weight-kg <float>] [-format md|json] [-now YYYY-MM-DD]
# Each flag falls back to its HEALTH_* env var (HEALTH_AGE, HEALTH_SEX, HEALTH_HEIGHT_CM, HEALTH_WEIGHT_KG).
# age, sex, and height-cm are required (one of flag or env var must be set).
```

The `-now` flag exists so tests can pin windowed numbers. Production callers should omit it (defaults to `time.Now()`).

### Outputs

- `-format md` (default): a single markdown document on stdout. Sections: Headline, Demographics, Cardiovascular (HR planning + zones + per-metric windowed stats + RHR/VO2 placement), Body composition (BMI/BMR/TDEE), Activity (step/distance/kcal/exercise windows + step buckets + steps-by-year), Workouts (by type + last-90d + per-session aggregates), Sleep, Other (SpO2/audio/respiratory), Trends, Caveats.
- `-format json`: the full `Report` struct, indented. Useful for testing or downstream tools.

### Memory

Holds the raw HR sample slice in memory (~6 MB for 250k samples) so it can compute percentiles and the all-time HR-zone histogram. Other metrics are kept as `[]DateValue` (date + numeric value); a multi-year export sits comfortably under 100 MB resident.

### Extending the analyzer

To add a new metric:

1. Append a slice to `AnalyzerSink` (`internal/healthanalyze/sink.go`) and add a `case` to `EmitRecord` (or `EmitWorkoutStatistic`) that captures it.
2. Add a `WindowStat` field to `Report` in `types.go`.
3. Compute the windows in `Build` (`aggregate.go`) using `windowStats`.
4. Render it in the appropriate section in `render.go`.
5. Extend `testdata/analyze_fixture.xml` and `aggregate_test.go` with at least one assertion.

To change a placement table (RHR or VO2 max norms): edit `norms.go`. The bands are intentionally explicit `{Lo, Hi, Label}` triples so they're easy to read and update.

To change windowing: every window-start is computed once at the top of `Build` from the supplied `now`. Adding a new window means adding a constant there and an entry to `windowStats`'s output slice.

### Verification

```
go test ./...                                               # all packages
go test ./internal/healthanalyze -run TestRender -v         # markdown rendering smoke
go run ./cmd/healthanalyze -input testdata/analyze_fixture.xml -age 30 -sex M -height-cm 175 -weight-kg 70 -now 2024-06-01
```
