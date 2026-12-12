# Developing PerfKit

The CLI targets Linux and uses Go 1.22 or later. The sample service requires JDK 21. You can run the Go tests without Java. The integration tests need permission to listen on loopback.

## Build and test

Run from the checkout root.

```sh
go build -o bin/perfkit .
go test ./...
go test -race ./...
go vet ./...
gofmt -l main.go internal
```

Format any files listed by the last command. Keep tests beside the code they exercise. Run `go mod tidy` after dependency changes and inspect both module files.

## Manual smoke test

Start the [sample service](README.md#run-the-local-demo) in another terminal. Use a temporary state directory in a subshell to preserve your existing latest report.

```sh
(
  export XDG_STATE_HOME="$(mktemp -d)"
  ./bin/perfkit init
  ./bin/perfkit collect api --url http://127.0.0.1:8080/sum/list --count 3 --interval 1
  ./bin/perfkit collect api --url http://127.0.0.1:8080/missing
  ./bin/perfkit report latest --no-color
)
```

Expect three successful attempts, then a 404 and a matching replay. Stop the demo with Ctrl+C and retry the same URL to check transport failure. The command can complete successfully while reporting a failed request. Inspect the recorded outcome.

## Reviewing changes

- For CLI changes, exercise direct and interactive dispatch. Check that piping or redirecting output suppresses the banner and live updates.
- For report changes, check 80 and 60 columns, with and without color. Include missing readings, zero values and a single sample.
- For measurement changes, preserve units and distinguish unavailable data from zero. Avoid combining cumulative and individual phase timings.
- For performance comparisons, hold workload and environment constant, alternate variants and record repeated measurements. Include correctness checks and variation.
- Review `git diff --cached` and `git diff --cached --check`. Exclude local reports, agent state, credentials and generated executables.
