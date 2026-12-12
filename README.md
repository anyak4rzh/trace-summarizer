# trace-summarizer

Trace summarizer: reads JSONL spans and prints latency percentiles per route.
Percentiles use nearest-rank over sorted durations. Blank lines and `#`
comment lines are skipped, so annotated captures work as-is.

```
go run . traces.jsonl --group route
```

Output columns: GROUP COUNT P50 P90 P99 MAX. Pass `--group status` to bucket
by status code, or `--group none` for one aggregate row.

Build with `go build -o trsum .` and test with `go test ./...`.
