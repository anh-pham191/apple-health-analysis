# health

A small Go CLI that streams an Apple Health `export.xml` and emits agent-friendly line-delimited JSON. The parser uses a streaming `encoding/xml` decoder so memory stays bounded regardless of export size, and ships with table-driven tests against a tiny synthetic fixture in `testdata/`. Designed so downstream agents work from normalized NDJSON rather than the raw multi-hundred-megabyte XML file.

## Quickstart

### 1. Build / Test

```
go test ./...
go build ./cmd/healthparse   # optional: produces ./healthparse binary
```

### 2. Run on the fixture

A quick sanity check against the synthetic fixture (expect three lines: one `record`, one `workout`, one `activitySummary`):

```
go run ./cmd/healthparse -input testdata/minimal_export.xml | head
```

### 3. Run on your real export

Unzip your Apple Health export so that `apple_health_export/export.xml` exists at the repo root, then:

```
go run ./cmd/healthparse > health.ndjson
```

Expect this to take a moment for a 500MB+ file. Progress is silent in v1 — there is no progress bar. The default `-input` path is `apple_health_export/export.xml`; pass `-input <path>` to override.

## Privacy

The Apple Health export and the parsed NDJSON are both sensitive (health and identifying metadata). Do not commit `apple_health_export/` or any `*.ndjson` outputs. Prefer writing output under `/tmp`. See `AGENTS.md` for the full guidance.

## More

- `AGENTS.md` — agent/automation contract: inputs, output schema, verification commands, extension points.
- `docs/superpowers/plans/2026-05-05-apple-health-go-parser.md` — design rationale and future-extension triggers.
