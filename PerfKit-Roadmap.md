# PerfKit | Java performance engineering on Linux Mint

**Goal** — Give a developer one terminal command to find a tool, collect measurements, investigate slow code, and verify a change. Go owns the CLI, HTTP timing, run storage and reporting. Java 21 is the first target for static source analysis, runtime diagnostics and benchmarking.

**Schedule** — 12 weeks at about 6–8 hours per week, adjustable by milestone. Week 3 targets v0.1. Commands below include planned features. See [progress](progress.md) for current capabilities and the [README](README.md) for runnable examples.

## What a developer should be able to do

A developer notices that /sum becomes slow under load. They run a repeatable test, capture JVM activity over the same interval, identify allocation sites, change one implementation detail, and compare the two runs. The report shows the evidence, the conditions, and what remains uncertain.

Use a separate, parameterized JMH benchmark to investigate how computation scales with input size. Keep request concurrency and algorithm input size independently adjustable.

## Java first, other languages later

Keep source analysis and runtime collection independently usable. Start with a Java syntax tree check for temporary collections inside loops. Record the rule, file, method, line and source revision. A source finding is a hypothesis. Correlate it with allocation samples from the same build and workload when available. Show unmatched findings separately. Add language adapters later using the same evidence fields.

## Current and planned repository layout

| Path | Responsibility |
|---|---|
| main.go | Program entry point and exit codes |
| internal/cli/ | Command parsing, initialization and collection orchestration |
| internal/collectors/ | HTTP timings and Linux process sampling |
| internal/runs/ | Run data, statistics, persistence and replay |
| internal/terminal/ | Live dashboard and formatted terminal reports |
| bin/perfkit | Compiled executable |
| legacy/ | Archived Bash implementation |
| analyzers/java/ | Planned Java source analysis and JVM evidence correlation |
| workloads/sum.js | Repeatable local k6 workload and response checks |
| examples/sum-api/ | Java 21 sample service with list and direct-loop endpoints |
| benchmarks/java/ | Maven JMH module with parameterized input sizes |
| analyzers/ | Growth fitting, memory analysis, diagnostic rules and comparison |
| internal/reports/ | Planned JSON and standalone HTML exports |
| config/ | Default sampling intervals and optional per-project regression budgets |
| tests/fixtures/ | Small, sanitized tool outputs and expected results |
| tests/ | Planned cross-language integration checks. Go tests live beside the implementation |
| .github/workflows/ | Build checks and optional performance runs |
| README.md | User-local installation, examples and uninstall instructions |

Create each file when its feature starts. Install the compiled Go executable under ~/.local/bin. Keep JVM helpers optional.

## Phase 1 · Collect a trustworthy baseline

### Week 1 — Go CLI and first measurement

- [x] Support interactive and direct commands, repeated requests and replay.
- [ ] Extend tests for exit codes and invalid arguments. Run `go test ./...` and `go vet ./...`.
- [ ] Port the archived tool catalog and aliases into Go. Add doctor as the expanded dependency check. Provide a plain menu when fzf is absent.
- [x] Add a local Java example. Both /sum/list and /sum/loop should sum integers 0 through 9,999 and return 49995000.
- [x] Implement one bounded GET with Go net/http. Capture status, connection time, time to first byte, total time and transport errors. Convert durations to milliseconds once.
- [x] Add a basic terminal summary and raw output from day one.

~~~bash
perfkit doctor
perfkit find allocation
perfkit collect api --url http://localhost:8080/sum/list
perfkit report latest
~~~

**Pass when** a valid response, a 404, and an unreachable port produce distinguishable outcomes. Missing k6 leaves the HTTP collector usable.

### Week 2 — Linux and JVM measurements

- [ ] Start with jcmd -l. Validate the selected PID, user access and process start time. Explain when a Java process is inside a different container namespace.
- [x] Sample CPU, RSS and threads from Linux procfs during HTTP collection with `--pid`. Check process identity and retain partial results.
- [ ] Add standalone process collection, read/write rates and context switches. Use ps for a snapshot when available. Label CPU as percent of one logical core, which may exceed 100%.
- [ ] Capture heap and GC snapshots with jcmd and compatible jstat output. Compute counter changes over the observation period. Preserve unsupported values as unavailable.
- [ ] Start a named, time-limited JFR recording with jcmd. Verify completion with jfr summary. Use JDK Mission Control for manual inspection.

~~~bash
perfkit collect process --pid 12345 --duration 30 --interval 1
perfkit collect jvm --pid 12345 --duration 30
~~~

**Pass when** a 30-second run produces timestamped samples and a readable recording. A process that exits midway produces a partial run with a reason. Ctrl+C stops only the work started by PerfKit.

### Week 3 — API load and synchronized collection · v0.1

- [ ] Learn virtual users, warmup, percentiles, request rates and response checks. Start with the local sample API.
- [ ] Use k6 to warm up for 15 seconds, then measure for 60 seconds at five virtual users. Record the pacing and load model. Exclude warmup from reported metrics.
- [ ] Start JVM and process collectors before measured traffic. Save actual start/end timestamps and report the overlap.
- [ ] Capture p50, p95, p99, request count, requests/sec, HTTP failures and incorrect bodies. Configure k6 to export the requested percentiles. Keep correctness failures visible alongside timings.

~~~bash
perfkit collect load --url http://localhost:8080/sum/list --pid 12345 --vus 5 --warmup 15 --duration 60
~~~

**Pass when** the report shows one workload and its corresponding JVM and process data. A wrong response with HTTP 200 fails the correctness check. A single HTTP request shows its own duration only.

## Phase 2 · Estimate scaling

### Week 4 — Build a controlled benchmark

- [ ] Learn JMH setup, @Param, warmup, measurement iterations, forks and consuming results. Keep input generation outside the timed method unless generation is the subject.
- [ ] Implement three known cases — indexed array access, full traversal and all-pairs comparison. Verify outputs before timing. Start at n = 128, 256, 512, 1024, 2048 and 4096.
- [ ] Use average time mode with consistent units, multiple forks and JSON output. Collect normalized allocated bytes per operation with the GC profiler. Save JVM flags, input distribution and seed.

~~~bash
perfkit benchmark --jar benchmarks/java/target/benchmarks.jar --filter Scaling
~~~

**Pass when** a fresh Maven build lists all benchmarks and repeated runs preserve each size, score, unit and variability. Keep JMH in its dedicated module.

### Week 5 — Estimate time and auxiliary space · v0.2

- [ ] For adjacent sizes, show T(2n)/T(n). Fit constant, log n, n, n log n and n² models with an intercept. Compare prediction errors on held-out sizes. Flag noisy, indistinguishable or insufficient data as inconclusive.
- [ ] For the teaching examples, instrument peak live auxiliary elements and maximum recursion depth. Exclude input storage and state how output storage is treated. Run instrumentation separately from timing.
- [ ] Compare an in-place traversal with a temporary array and recursive traversal. Report allocation volume, peak auxiliary storage and recursion depth separately. For arbitrary code without a peak-space measurement, leave auxiliary space unknown.

~~~bash
perfkit complexity --run RUN_ID
~~~

**Pass when** known examples yield plausible scaling over the measured range, a noisy fixture yields an inconclusive result, and a method allocating many short-lived objects cannot be mislabeled as having linear peak space. Experimental fits are estimates. Include the algorithmic reasoning alongside them.

## Phase 3 · Understand heap, stack and object layout

### Week 6 — Heap, allocations and GC

- [ ] Compare /sum/list and /sum/loop with the same input, warmup and workload. Inspect Integer and Object[] allocation sites in JFR. Use JMH bytes/op for controlled method-level comparisons.
- [ ] Track heap used, committed and maximum, GC count changes, and pause distributions from recorded pause events. Report sample counts. Use comparable post-GC observations when assessing retention.
- [ ] Add a separate heap-dump command with an explicit destination and confirmation. Explain pause time, free-space requirements and sensitive contents. Open a local demo dump in Eclipse MAT and inspect retained sizes and paths to GC roots.

**Pass when** the report distinguishes frequent allocation from live heap growth. Include the allocation stack trace or recording location supporting each finding.

### Week 7 — Stack, native memory and object internals · v0.3

- [ ] Launch a demo JVM with -XX:NativeMemoryTracking=summary. Collect VM.native_memory baseline and summary.diff with jcmd. Record thread stack reserved and committed memory when exposed.
- [ ] Capture Thread.print for observed call stacks and contention. Compare an iterative example against bounded recursion using a separate depth counter.
- [ ] Add a Java Object Layout example for an ArrayList, its backing array and reachable objects. Label shallow size, graph footprint and MAT retained size separately.

~~~bash
perfkit memory --pid 12345 --duration 30
perfkit layout --example array-list
~~~

**Pass when** the report explains the difference between reserved memory, committed memory and observed call depth. Missing NMT produces instructions for a future JVM launch. Per-method stack bytes remain unknown without dedicated evidence.

## Phase 4 · Diagnose bottlenecks

### Week 8 — Evidence-based findings · v0.4

- [ ] Add perfkit scan --lang java --path PATH. Test a flagged example and a clean example. Link a finding to matching JFR evidence and test mismatched revisions.

- [ ] Build small local examples for CPU-heavy work, frequent allocation, lock contention and simulated I/O waiting.
- [ ] Implement rules that attach a metric, time window, evidence file, possible cause and next check. Support multiple findings and an insufficient-evidence result.
- [ ] For high p95 and low CPU, inspect waiting and I/O evidence before naming a dependency. For rising heap, check comparable GC cycles and retained objects before reporting suspected retention.

~~~bash
perfkit diagnose --run RUN_ID
~~~

**Pass when** each demo points to a useful next investigation and missing metrics never trigger a false diagnosis.

## Phase 5 · Compare code changes

### Week 9 — Baselines and regression checks · v0.5

- [ ] Record source revision and dirty state, workload identity, Java version, JVM flags, hardware, input size, concurrency, pacing and profiling settings.
- [ ] Repeat each variant at least three times, alternating the order. Show per-run values, median and spread. Flag mismatched configurations and failed correctness checks.
- [ ] Compute percentage change as 100 × (candidate − baseline) / baseline. Use absolute change for zero baselines. Treat lower latency and higher throughput as improvements when correctness is equal.

~~~bash
perfkit compare --baseline BASE_ID --candidate NEW_ID
~~~

**Pass when** unchanged runs show their normal variation, a deliberate slowdown is visible, and an incompatible workload gets a clear explanation. Select budgets after measuring normal variation.

## Phase 6 · Make reports easy to read

### Week 10 — Terminal, JSON and HTML · v0.6

- [x] Render an inline dashboard and responsive terminal report with aligned phase bars, process trends and missing values.

- [ ] Render all formats from one versioned result schema. Put correctness, workload, key measurements and uncertainty first.
- [ ] Add time-aligned CPU, heap, GC and latency charts when time-series data exists. Plot scaling against input size. Label units and missing periods.
- [ ] Escape HTML, remove credentials and query strings, and keep raw dumps and recordings out of shared reports. Make HTML viewable offline.
- [ ] Add fzf selection for saved runs and a plain text fallback.

~~~bash
perfkit report latest --format html
perfkit report RUN_ID --format json
~~~

**Pass when** all formats agree on the values, the HTML opens offline, and a partial run clearly identifies missing collectors.

## Phase 7 · Automate verification and release

### Week 11 — CI and monitoring

- [ ] Run Go formatting checks, go vet, Go tests, fixture tests, Java tests and short local smoke tests on pull requests.
- [ ] Use a scheduled or manually triggered workflow for repeated benchmarks on a stable runner. Start with advisory comparisons and gate only reproducible regressions.
- [ ] Add optional Micrometer and Prometheus integration for a Spring Boot demo with a Grafana dashboard. Reuse metric names and units from the CLI. Keep local collection usable independently.

**Pass when** a broken parser fails CI, timing noise receives an advisory, and a reproducible regression can fail a configured budget.

### Week 12 — Linux Mint release · v1.0

- [ ] Test user-local install, upgrade and uninstall on Linux Mint with JDK 21. Check paths with spaces, missing tools, concurrent runs and interrupted recordings.
- [ ] Document the quick start, metric definitions, limits, sample reports and troubleshooting. Provide a local practice workflow that requires no external service.
- [ ] Demonstrate a before-and-after change from API symptom to Java allocation site, corrected implementation and repeated measurements.

**Pass when** a developer can install PerfKit, locate a tool, run the demo, inspect evidence and compare implementations using the README alone.

## Planned data contract for every run

Use ${XDG_STATE_HOME:-$HOME/.local/state}/perfkit/runs/ with one private directory per UTC timestamp plus a unique suffix. Write to temporary files and rename completed results atomically. Use an explicit status for running, complete, partial, failed and interrupted runs.

| File | Content |
|---|---|
| manifest.json | Schema version, run ID, timestamps, target, workload settings, tool versions, environment and status |
| raw/ | Original collector output, errors and optional JFR recording |
| samples.csv | Timestamp, source, metric, value, unit and target for time-series data |
| summary.json | Aggregates, sample counts, units, missing-data reasons and correctness checks |
| findings.json | Evidence references, hypotheses and next checks |
| report.html | Optional offline report |

Use milliseconds for request and pause durations, nanoseconds/op for method timing, bytes for storage, bytes/op for allocation volume and bytes/sec for rates. Keep null distinct from zero. Preserve original units in raw data. Store only sanitized target details. Never evaluate user-provided strings as shell code.

## Run the current Go CLI

Start `java examples/sum-api/SumApi.java` in another terminal with JDK 21.

~~~sh
go run . init
go run . collect api --url http://127.0.0.1:8080/sum/list --count 3
go run . report latest
~~~

The current collector writes `result.json`, `samples.ndjson` and per-request files in `raw/`. The full data contract above is planned. Go timings use different measurement boundaries from the archived curl collector. Establish fresh baselines after migration.
