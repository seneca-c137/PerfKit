# PerfKit progress

**2026-12-13 · Phase 1 · Pre-v0.1**

The Go CLI measures sequential HTTP GET requests and can sample one local Linux process during the same run. The [quick start](README.md) uses a Java 21 service on loopback.

## Working today

| Area | What you can verify |
| --- | --- |
| CLI | Run direct commands or launch the interactive prompt. Use `help`, `init`, `collect api` and `report latest`. |
| HTTP | Inspect connection phases, latency percentiles, status and errors. Redirects are recorded without being followed. |
| Process | Add `--pid` for CPU, RSS and thread trends. A missing baseline leaves CPU unavailable. Sampling stops on PID reuse. |
| Reports | Live updates stay inline. Completed reports align timing bars and metrics, moving trends below the values on narrow terminals. |
| Storage | Each run saves JSON and per-attempt data. Replay uses the latest published run, including interrupted collections. |
| Example | Both Java endpoints return 49995000. A matching answer alone says nothing about relative performance. |

## Next milestones

1. Finish Week 1 by covering argument and exit-code edge cases, porting catalog search and adding dependency checks.
2. Complete Linux sampling with I/O and context switches. Add JVM discovery, heap and GC snapshots, then bounded flight recordings.
3. Establish v0.1 with a warmed-up, repeatable load test, correctness checks and synchronized process and JVM measurements.

See the [roadmap](PerfKit-Roadmap.md) for later work. Java source analysis, automated comparisons and standalone HTML exports are planned. The current HTTP collector does not validate response bodies or measure JVM heap usage.

## How to check this snapshot

Run the [contributor checks](CONTRIBUTING.md). For a manual check, use the demo, run a successful request and a missing route, then replay the last report. Keep the run ID for each result because `latest` changes after every collection.
