# health

A small Go CLI that streams an Apple Health `export.xml` and emits agent-friendly line-delimited JSON. The parser uses a streaming `encoding/xml` decoder so memory stays bounded regardless of export size, and ships with table-driven tests against a tiny synthetic fixture in `testdata/`. Designed so downstream agents work from normalized NDJSON rather than the raw multi-hundred-megabyte XML file.

## Quickstart

TODO: Quickstart will be filled in by Task 7 (build, test, and run-on-real-export commands plus output redirection).
