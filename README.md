# Intelligent Deployment Verification

> Know what changed. Detect what broke. Decide whether to proceed.

Intelligent Deployment Verification (`idv`) is an open-source CLI tool that
helps engineering teams validate deployments.

Today it runs concurrent HTTP health checks from a YAML file and returns an
exit code your pipeline can act on. The goal is to compare system behavior
before and after a deployment, identify regressions, and recommend whether to
proceed. See the [roadmap](#roadmap) for what is still to come.

## Why?

A successful deployment does not necessarily mean a healthy application.

CI/CD pipelines can confirm that an application was built and deployed while
missing runtime issues such as increased latency, elevated error rates, memory
consumption, or degraded availability. This tool aims to close that gap.

## Project Status

Early development. Configuration validation and HTTP health checks work;
baseline collection and before/after comparison are not implemented yet.

## Getting Started

You need the Go version listed in [go.mod](go.mod) or newer, and `make`.

```bash
git clone https://github.com/somarkn99/intelligent-deployment-verification.git
cd intelligent-deployment-verification
make build
./bin/idv check --config examples/demo.yaml
```

The demo calls public endpoints and includes checks that fail on purpose, so it
exits with a non-zero code.

To set a version at build time, run `make build VERSION=0.1.0`.

## Usage

| Command | Description |
| --- | --- |
| `idv validate` | Validate the configuration file without sending requests |
| `idv check` | Run the configured HTTP health checks |
| `idv --version` | Print the version |

| Flag | Commands | Default | Description |
| --- | --- | --- | --- |
| `-c`, `--config` | `validate`, `check` | `idv.yaml` | Path to the configuration file |
| `-w`, `--workers` | `check` | `5` | Maximum number of concurrent checks |

Example `idv check` output:

```text
Intelligent Deployment Verification

Project: idv-demo
Environment: testing
Worker limit: 5

Running HTTP health checks...

CHECK             STATUS   EXPECTED   ACTUAL   LATENCY
healthy-api       PASS     200        200      716.346ms
unavailable-api   FAIL     200        503      716.289ms

[FAIL] unavailable-api: expected HTTP 200, got HTTP 503

Total: 2 | Passed: 1 | Failed: 1 | Errors: 0
one or more health checks failed
```

### Exit codes

| Code | Meaning |
| --- | --- |
| `0` | The command succeeded; for `check`, every check passed |
| `1` | At least one check returned an unexpected HTTP status |
| `2` | A check could not be completed (such as a timeout or connection error), the configuration is invalid, or another error occurred |

If a run has both failed and incomplete checks, the exit code is `2`.

## Configuration

```yaml
version: 1

project:
  name: example-api
  environment: production

checks:
  http:
    - name: api-health
      url: https://api.example.com/health
      method: GET
      expected_status: 200
      timeout: 5s

verification:
  samples: 10
  interval: 3s
  warmup: 15s

thresholds:
  response_time_increase_percent: 30
  error_rate_increase_pp: 2
```

| Field | Rules |
| --- | --- |
| `version` | Must be `1` |
| `project.name`, `project.environment` | Required |
| `checks.http` | At least one check |
| `checks.http[].name` | Required and unique |
| `checks.http[].url` | HTTP or HTTPS URL |
| `checks.http[].method` | `GET` or `HEAD` |
| `checks.http[].expected_status` | 100 to 599 |
| `checks.http[].timeout` | Duration greater than zero, such as `5s` |
| `verification.samples` | Greater than zero |
| `verification.interval` | Duration greater than zero |
| `verification.warmup` | Duration of zero or more |
| `thresholds.response_time_increase_percent` | Zero or more |
| `thresholds.error_rate_increase_pp` | 0 to 100, in percentage points |

- `verification` and `thresholds` are validated but **do not affect `idv check`
  yet**. They are reserved for baseline comparison. `verification.samples` and
  `verification.interval` must still be set.
- Unknown fields are rejected, so typos are caught early.
- Redirects are not followed. To check a redirecting URL, set `expected_status`
  to the redirect code, such as `301`.

More examples are in [examples/](examples/).

## Roadmap

- [x] Configuration loading and validation
- [x] Concurrent HTTP endpoint health checks
- [x] Terminal report and exit codes for CI/CD
- [ ] Pre-deployment baseline collection
- [ ] Post-deployment comparison of response times and error rates
- [ ] Configurable verification policies
- [ ] Git change analysis
- [ ] Prometheus integration
- [ ] CPU and memory usage comparison
- [ ] Automated risk assessment and Go/No-Go recommendations
- [ ] JSON and Markdown reports
- [ ] Docker support

## Development

| Command | Description |
| --- | --- |
| `make build` | Build the binary to `bin/idv` |
| `make test` | Run the tests |
| `make check` | Run `go vet` and the tests |
| `make race` | Run the tests with the race detector |
| `make coverage` | Run the tests and print a coverage summary |
| `make fmt` | Format the code |
| `make clean` | Remove build output |

```text
cmd/idv/             Entry point
internal/cli/        Commands and exit codes
internal/config/     Configuration loading and validation
internal/checks/     HTTP checker and concurrent runner
internal/reporters/  Terminal output
examples/            Sample configurations
```

## License

[MIT](LICENSE)
