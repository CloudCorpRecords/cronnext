# BUILD — cronnext (Go)

Date: 2026-12-06. Status: built and tested locally, staged, NOT published.

## What it does

Cron expression calculator. Parses standard 5-field cron expressions
(lists, ranges, steps, month/weekday names, Sunday as 0 or 7) and the
@daily/@hourly/@weekly/@monthly/@yearly/@midnight descriptors; lists
the next N run times after an explicit reference time; validates; and
explains an expression in plain English. Standard cron OR semantics
when both day-of-month and day-of-week are restricted. Impossible
expressions (e.g. February 31) error out on a bounded 5-year search
instead of looping.

Fleet shape: one binary, CLI + MCP stdio server over the same logic
(tools: cron_next, cron_validate, cron_explain). Go standard library
only, zero external module dependencies, no network access.

## Toolchain note

The pre-existing ~/workspace/tools/go tree is a mismatched source
checkout (go1.23.4 binary over newer stdlib sources) and cannot compile
anything that rebuilds the standard library. This build used a clean
official go1.23.4 tarball installed at ~/workspace/tools/go-clean.

## Test output

```
$ gofmt -l .        (no output after one formatting pass on cron.go)
$ go vet ./...      (clean)
$ go test ./...
ok  github.com/CloudCorpRecords/cronnext  0.218s
```

12 test functions, all passing: every-15-minutes, weekday-morning
across a weekend, @daily descriptor, leap day, February-31 error,
DOM/DOW OR semantics, Sunday-as-7, NextN monthly, stepped range,
12 parse-error cases, month names, explanations.

CLI smoke (verified):
- `next "*/15 * * * *" --from 2026-01-05T10:07:00Z --count 3` →
  10:15, 10:30, 10:45
- `validate "30 9 * * mon-fri"` → valid
- `explain "30 9 * * mon-fri"` → "at 09:30, on Mon, Tue, Wed, Thu,
  Fri, every month"
- `next "@daily" --from 2026-06-15T13:45:00Z --json` →
  {"expression":"@daily","next":["2026-06-16T00:00:00Z"]}

MCP smoke (verified over stdio): initialize → protocolVersion
2024-11-05, serverInfo cronnext 0.1.0; tools/list → 3 tools;
tools/call cron_next ("0 9 * * mon", from 2026-01-05, count 2) →
2026-01-05T09:00:00Z and 2026-01-12T09:00:00Z.

## Files

- go.mod — module github.com/CloudCorpRecords/cronnext, go 1.23
- cron.go — parser, evaluator, explainer
- main.go — CLI (next / validate / explain / mcp)
- mcp.go — MCP stdio server (JSON-RPC 2.0, stdlib only)
- cron_test.go — unit tests
- README.md, LICENSE (MIT), server.json (io.github.CloudCorpRecords/cronnext)
- .goreleaser.yaml — release layout for publish time
- BUILD.md — this record
