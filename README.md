# health

Two Go CLIs over an Apple Health `export.xml`:

- **`healthparse`** — streams the XML and emits agent-friendly line-delimited JSON. The parser uses a streaming `encoding/xml` decoder so memory stays bounded regardless of export size. Use this when you want to grep / `jq` raw normalized records.
- **`healthanalyze`** — wraps the same parser with an in-memory aggregator and renders a personalized markdown report (heart-rate zones, RHR/VO2 norm placement, BMI, BMR, TDEE, activity windows, sleep, workouts, trends). Use this when you want a finished report, not raw rows.

Both ship with table-driven tests against synthetic fixtures in `testdata/`.

## Quickstart

### Build / Test

```
go test ./...
```

### Parse XML to NDJSON

```
go run ./cmd/healthparse -input testdata/minimal_export.xml | head     # sanity check
go run ./cmd/healthparse > /tmp/health.ndjson                          # real export
```

Default `-input` is `apple_health_export/export.xml`. Expect ~15–20s on a 500MB export.

### Analyze and render a report

Demographics are read from environment variables (or matching flags). Copy `.env.example` to `.env`, fill in your values, then:

```
set -a; source .env; set +a
go run ./cmd/healthanalyze
```

Or pass flags explicitly: `-age`, `-sex`, `-height-cm`, `-weight-kg`. Required: age, sex, height. Weight is optional — falls back to `$HEALTH_WEIGHT_KG`, then to the latest `BodyMass` record. Output is markdown to stdout (`-format json` for the structured `Report` object). Takes ~6–8s end-to-end.

## Privacy

The Apple Health export, `.env`, and any parsed NDJSON are sensitive (health + identifying metadata). All three are gitignored — do not commit them. Prefer writing NDJSON under `/tmp` and deleting after use. The analyzer holds aggregates in memory only — nothing is written to disk. See `AGENTS.md` for the full guidance.

## More

- `AGENTS.md` — agent/automation contract: inputs, output schema, verification commands, extension points.
- `docs/superpowers/plans/2026-05-05-apple-health-go-parser.md` — design rationale and future-extension triggers.
