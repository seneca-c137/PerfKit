# PerfKit

PerfKit measures HTTP latency and optionally samples a Linux process while requests run. Use it to investigate where time goes and inspect the recorded evidence after a run.

[Progress](progress.md) · [Roadmap](PerfKit-Roadmap.md) · [Contributing](CONTRIBUTING.md)

## Build

Use Linux with Go 1.22 or later. JDK 21 is needed only for the Java demo.

```sh
go build -o bin/perfkit .
./bin/perfkit init
./bin/perfkit help
```

## Run the local demo

In a separate terminal, start the [sample service](examples/sum-api/SumApi.java).

```sh
java examples/sum-api/SumApi.java
```

The server prints its PID and listens on 127.0.0.1. Append a port such as `8081` if 8080 is occupied. Both `/sum/list` and `/sum/loop` return `49995000`. The first builds a list and the second sums directly. Stop the server with Ctrl+C.

In your original terminal, run the following commands. Replace `12345` with the printed PID, or omit `--pid 12345` for HTTP measurements alone.

```sh
./bin/perfkit collect api --url http://127.0.0.1:8080/sum/list --pid 12345 --count 10 --interval 1
./bin/perfkit report latest
```

Change the path to `/sum/loop` to try the other implementation. PerfKit samples the process you identify. It cannot infer which process serves a URL.

## Interactive mode

Launch `./bin/perfkit` or `go run .` in a terminal. At the prompt, enter one command per line.

```text
help
collect api --help
collect api --url http://127.0.0.1:8080/sum/loop --count 5 --interval 1
report latest --no-color
exit
```

The prompt splits input on whitespace. Use direct shell commands when arguments need quoting. Direct commands, redirected output and piped input skip the startup banner.

## Reading the report

- The live view refreshes each second in a supported interactive terminal. A fast run can go straight to its final report. Redirect output for a static report, or use `--no-color` or `NO_COLOR=1` to disable color.
- Each GET has a ten-second timeout. Redirects are recorded without following them. Defaults are one attempt and no delay.
- Requests run sequentially with a fresh connection per attempt. The interval in seconds is a delay between attempts. Throughput includes delays. Total latency includes failed attempts. Phase statistics exclude unavailable observations in the latency table. The breakdown divides each phase's measured time by the number of attempts, and percentages use total elapsed request time. TTFB includes connection setup. Response wait can include both network and application time.
- Percentiles use nearest rank. With ten valid observations, P95 and P99 both select the maximum.
- CPU uses changes in process CPU time divided by wall time. One busy logical core is 100%. Intervals shorter than 100 ms are skipped. The CPU average covers the measured window. RSS and thread averages use the arithmetic mean of snapshots. RSS includes resident pages from the whole process. JVM heap and garbage collection require separate instrumentation.
- Graphs show trends relative to each series' range. Long series use the maximum per bucket. Observed peaks may miss short spikes.
- Ctrl+C saves completed attempts with an interrupted status and exits with code 130. If the target exits, HTTP measurement continues and the report marks process data as partial.

Results are private to the current user's state directory under
`${XDG_STATE_HOME:-$HOME/.local/state}/perfkit/runs/<run_id>/`.
Each run includes `result.json`, `samples.ndjson` and individual files under `raw/`.

## Project layout

The root `main.go` keeps `go run .` available. Tests live beside the code they cover.

| Directory | Responsibility |
| --- | --- |
| `internal/cli/` | Parse arguments, initialize state and coordinate collection |
| `internal/collectors/` | Measure HTTP timings and sample Linux processes |
| `internal/runs/` | Calculate statistics, save measurements and load results |
| `internal/terminal/` | Render the dashboard and final report |
| `examples/sum-api/` | Local Java sample service |
| `bin/` | Local build output |
| `legacy/` | Archived Bash scripts and jq report |

Run `go test -race ./...` and `go vet ./...` from the project root. Integration tests start temporary HTTP servers on loopback.
