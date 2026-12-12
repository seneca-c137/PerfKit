# PerfKit

**Measure HTTP latency and watch the Linux process serving your requests, all in one terminal.**

PerfKit is a Go CLI for investigating slow applications. It breaks down request time, samples CPU, resident memory and threads, and saves each run locally so you can revisit the evidence.

[Quick start](#quick-start) · [Example report](#example-report) · [Project goals](#project-goals) · [Roadmap](PerfKit-Roadmap.md) · [Contributing](CONTRIBUTING.md)

**Status — pre-v0.1.** HTTP measurements work with any HTTP or HTTPS endpoint. Process monitoring requires a local Linux PID. Java is the first target for deeper analysis. JVM profiling, source analysis and automated comparisons are still on the [roadmap](PerfKit-Roadmap.md).

## Project goals

Suppose an endpoint slows down under load. Did connection setup get slower? Is the application waiting on another service? Is a hot loop creating short-lived objects? Each question calls for different evidence.

The goal is to follow one performance problem from the first slow request to a verified code change.

1. **Reproduce the symptom.** Record the workload, response correctness and latency distribution so another developer can repeat the experiment.
2. **Connect requests to runtime behavior.** Align latency with operating system and JVM measurements from the same time window.
3. **Find code worth investigating.** Combine source analysis with traces and allocation samples. Show the supporting evidence, possible causes and what remains unknown.
4. **Measure how code scales.** Vary input size separately from request concurrency. Distinguish allocation volume from peak auxiliary storage.
5. **Verify a change.** Compare repeated runs under matching conditions, show variation and check that results are still correct.

The Go core will handle collection, storage and reporting. Language-specific adapters will supply source and runtime evidence, starting with Java and expanding to other languages as support matures.

## Quick start

Use **Linux with Go 1.22 or later**. The CLI runs locally without a database or monitoring service.

```sh
git clone https://github.com/seneca-c137/PerfKit.git
cd PerfKit
```

From the repository root, build the CLI and initialize its local state directory.

```sh
go build -o bin/perfkit .
./bin/perfkit init
./bin/perfkit help
```

If you already have a service running, replace the URL below with an endpoint you want to measure. Otherwise, start the [local demo](#run-the-local-demo) first.

```sh
./bin/perfkit collect api --url http://127.0.0.1:8080/sum/list --count 5 --interval 1
./bin/perfkit report latest
```

### Run the local demo

With **JDK 21** installed, start the [sample service](examples/sum-api/SumApi.java) in a second terminal.

```sh
java examples/sum-api/SumApi.java
```

It prints its PID and listens on `127.0.0.1:8080`. If the port is busy, append `8081` to the command and adjust the URLs below. Stop the service with Ctrl+C when finished.

| Endpoint | Implementation | Expected body |
| --- | --- | --- |
| `/sum/list` | Build an integer list, then sum its elements | `49995000` |
| `/sum/loop` | Sum the same integers directly in a loop | `49995000` |

In your first terminal, replace `12345` with the PID printed by Java. Run the same request sequence against each endpoint.

```sh
PID=12345
./bin/perfkit collect api --url http://127.0.0.1:8080/sum/list --pid "$PID" --count 5 --interval 1
./bin/perfkit collect api --url http://127.0.0.1:8080/sum/loop --pid "$PID" --count 5 --interval 1
```

Watch the inline dashboard and keep both run IDs. Each collection updates `latest`. These short runs demonstrate the workflow. JVM warmup, request overhead and normal variation can easily obscure differences between the two methods.

## Example report

This excerpt comes from a local five-request run against `/sum/list`. Timings and resource usage will vary.

```text
Requests 5   Successful 5   Failed 0
Duration 4.027s   Throughput 1.24 req/s

Metric               Min       Avg       P50       P95       P99       Max
Total               3.02      4.79      5.67      6.38      6.38      6.38
TTFB                2.84      4.65      5.56      6.22      6.22      6.22
Response wait       2.02      3.79      4.69      5.06      5.06      5.06
Download            0.10      0.14      0.13      0.18      0.18      0.18
Latency  █▇▇▁▁

Metric      Current         Avg        Peak         Min  Trend
CPU            1.0%        1.0%        1.0%        1.0%  ▁▄█▇
RSS       112.6 MiB   119.8 MiB   121.5 MiB   112.6 MiB  ████▁
Threads        24.0        24.4        25.0        24.0  ██▁▁▁

Largest measured phase: Response wait (79.0% of total time).
```

In this run, the client spent an average of **3.79 ms** waiting for the first response byte after sending the request. That interval includes network and server work. A useful next step is to compare it with server-side traces before attributing the delay to a particular method.

## Using the CLI

Run `./bin/perfkit` or `go run .` in a terminal to open the interactive prompt. Enter one command per line.

```text
help
collect api --help
collect api --url http://127.0.0.1:8080/sum/loop --count 5 --interval 1
report latest --no-color
exit
```

The prompt splits input on whitespace. Use direct shell commands for arguments that need quoting. Direct commands, piped input and redirected output skip the startup banner.

| Command or option | Behavior |
| --- | --- |
| `init` | Create the local run directory before the first collection |
| `collect api --url URL` | Send an HTTP or HTTPS GET with a ten-second timeout |
| `--count N` | Make N sequential attempts, default 1 |
| `--interval SECONDS` | Wait between attempts, default 0. Fractional seconds are supported |
| `--pid PID` | Sample one local Linux process and its threads. Supply the PID yourself |
| `report latest` | Display the most recently published run without sending new requests |
| `--no-color` | Disable color for collection or replay. `NO_COLOR=1` also works |

The dashboard refreshes once a second in supported terminals. Fast requests may finish before the first refresh. Redirect output for a static report. Ctrl+C during direct collection saves completed attempts, marks the run interrupted and exits with code 130.

## Reading the measurements

- **Requests.** PerfKit opens a fresh connection for each attempt. It records redirects without following them. HTTP errors and transport failures appear in the report. A successful status alone does not verify the response body.
- **Latency.** Times are in milliseconds. Total latency includes failed attempts. Throughput includes the delay between requests, so it describes this sequential run. Use a load test to estimate capacity.
- **Time breakdown.** Time to first byte (TTFB) includes connection setup. The latency table skips unavailable readings. Each breakdown bar shows a phase's share of total request time across all attempts. Its average uses the full attempt count. An unavailable phase shows `n/a` and a measured zero shows `0.00 ms`.
- **Percentiles.** PerfKit uses nearest rank. With five or ten observations, both P95 and P99 select the maximum. Collect more samples before drawing conclusions about tail latency.
- **CPU.** One fully occupied logical core is 100%. A multithreaded process can exceed 100%. CPU needs two readings at least 100 ms apart. The average covers the measured window.
- **Memory and threads.** RSS is resident memory for the entire process, including memory outside the JVM heap. RSS and thread averages use snapshots. If the process exits, HTTP requests continue and the report identifies partial process data.
- **Trends.** Each sparkline uses its own range. Long series show the maximum per bucket. Sampling can miss short spikes.

## Saved results

Each run has a directory under `${XDG_STATE_HOME:-$HOME/.local/state}/perfkit/runs/<run_id>/`.

| File | Contents |
| --- | --- |
| `result.json` | Run ID, target, duration, outcomes, statistics, requests and optional process samples |
| `samples.ndjson` | One JSON record per completed request attempt |
| `raw/sample-N.json` | Individual measurement for attempt N |

The `latest` symlink points to the most recently published run, including an interrupted one. Review paths, addresses and error messages before sharing results. Keep credentials and private endpoint details out of public issues.

## Planned milestones

| Target | What the milestone adds |
| --- | --- |
| v0.1 | Tool discovery, dependency checks, JVM snapshots, Java Flight Recorder and synchronized k6 load tests with response checks |
| v0.2 | JMH benchmarks and estimates of time and auxiliary space growth across input sizes |
| v0.3 | Allocation, garbage collection, heap retention, stack, native memory and object layout analysis |
| v0.4 | Java source checks linked to runtime evidence, with explicit uncertainty and suggested follow-up checks |
| v0.5 | Repeated baseline comparisons, workload compatibility checks and regression budgets |
| v0.6 | Consistent terminal, JSON and offline HTML reports with aligned time-series charts |
| v1.0 | CI verification, optional Prometheus and Grafana integration, and tested Linux Mint installation, upgrade and removal |

See [current progress](progress.md) for what is implemented and the [full roadmap](PerfKit-Roadmap.md) for acceptance criteria.

## Contributing

A good first contribution is a test for an invalid CLI argument, a missing measurement or a narrow terminal. For a bug report, include the command, expected and actual output, Linux and Go versions, and a sanitized example. For a performance claim, include the workload, repetitions and observed variation.

| Source | Responsibility |
| --- | --- |
| [CLI](internal/cli/) | Direct commands, interactive prompt and collection lifecycle |
| [Collectors](internal/collectors/) | HTTP timing and Linux process sampling |
| [Runs](internal/runs/) | Statistics, storage and replay |
| [Terminal](internal/terminal/) | Banner, dashboard and final report |
| [Legacy](legacy/) | Archived Bash implementation |

Run `go test ./...`, `go test -race ./...` and `go vet ./...` before submitting changes. The integration tests start temporary HTTP servers on loopback. See [CONTRIBUTING.md](CONTRIBUTING.md) for the manual smoke test.

## License

A project license has not yet been selected.
