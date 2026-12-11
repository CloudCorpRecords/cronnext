# cronnext

A cron expression calculator: parse and validate standard 5-field cron
expressions, list their next run times, and explain them in plain
English. Pure local computation, Go standard library only, no network
access and no external dependencies.

Part of the CloudCorpRecords fleet: one binary that works as a CLI and
as an MCP server over the same logic.

## CLI

```
cronnext next "*/15 * * * *" --from 2026-01-05T10:07:00Z --count 3
# 2026-01-05T10:15:00Z
# 2026-01-05T10:30:00Z
# 2026-01-05T10:45:00Z

cronnext validate "30 9 * * mon-fri"
# valid

cronnext explain "30 9 * * mon-fri"
# at 09:30, on Mon, Tue, Wed, Thu, Fri, every month
```

Expressions support lists (`1,15`), ranges (`9-17`), steps (`*/15`,
`9-17/2`), month and weekday names (`jan`, `mon-fri`), Sunday as 0 or
7, and the descriptors `@yearly`, `@monthly`, `@weekly`, `@daily`,
`@midnight`, `@hourly`. When both day-of-month and day-of-week are
restricted, standard cron OR semantics apply. The reference time is an
explicit input (`--from`, RFC 3339), so output is deterministic;
without `--from` the CLI uses the current time.

## MCP

`cronnext mcp` serves three tools over stdio:

- `cron_next` — expression, from (RFC 3339), count → next run times
- `cron_validate` — expression → `{valid: true|false}`
- `cron_explain` — expression → plain-English summary

## Build and test

```
go build ./...
go test ./...
```

## License

MIT
