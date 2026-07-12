# cronnext-cli

Cron next-run planner for five-field expressions. Prints the next matching minutes; JSON output is available for scripts.

## Quick start

```sh
go build ./cmd/cronnext
./cronnext "0,15,30,45 * * * *" --count 5 --from 2024-01-01T00:07:00Z
```

Output:

```text
2024-01-01 00:15 UTC
2024-01-01 00:30 UTC
2024-01-01 00:45 UTC
2024-01-01 01:00 UTC
2024-01-01 01:15 UTC
```

## Flags

| Flag | Default | Notes |
| --- | --- | --- |
| `--count N` | `5` | Positive number of run times to print. |
| `--json` | off | Emit a JSON array of RFC3339 timestamps. |
| `--from TIME` | now | RFC3339 start; next runs are strictly after it. |

Expression fields: `minute hour day-of-month month day-of-week`. Supports `*`, lists, ranges, steps, and three-letter month/day names. Day-of-week is 0-6 with Sunday as 0.

## Examples

Every 15 minutes as JSON:

```sh
./cronnext "*/15 * * * *" --count 2 --from 2024-01-01T00:00:00Z --json
```

```json
[
  "2024-01-01T00:15:00Z",
  "2024-01-01T00:30:00Z"
]
```

Weekday mornings:

```sh
./cronnext "30 8 * * mon-fri" --count 3
```

## Exit codes

- `0`: printed requested run times.
- `1`: invalid cron expression.
- `2`: bad flags or missing expression.

## Build and test

```sh
git clone https://github.com/ooi23/cronnext-cli
cd cronnext-cli
go test ./...
go vet ./...
```
