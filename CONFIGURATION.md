# Project and experiment configuration

Chaos Lab stores configuration inside each project. These files are local and
can be committed to the project repository when they contain no secrets.

## Guided terminal menu

Run `chaos` in an interactive terminal, or run `chaos ui`, to open the numbered
menu. It guides project setup, target registration, experiment creation,
validation, read-only plan previews, and confirmed local-proxy runs. Existing
subcommands remain available for direct use and scripted workflows. A run only
affects traffic explicitly sent through the printed proxy URL.

## Project marker

`chaos init` creates `.chaos/config.yaml`:

```yaml
name: my-service
version: 1
```

The marker identifies the project. The CLI resolves it from the current
directory and parent directories, or from the directory passed to `--project`.

## Targets

Add the first supported target with:

```sh
chaos target add local-api --url http://localhost:8080/health
```

The target is saved to `.chaos/targets/local-api.yaml`:

```yaml
version: 1
name: local-api
type: http
url: http://localhost:8080/health
```

For this initial schema, target URLs must use HTTP or HTTPS and resolve by name
to `localhost` or a loopback IP address. URL credentials are rejected. This
validation does not make a network request. Explicit ports must be in the range
1–65535, and URL fragments are not allowed.

Show a registered target with:

```sh
chaos target show local-api
```

This reads and validates the saved target definition. It does not contact the
service.

## Experiments

Create a latency definition after registering its target:

```sh
chaos experiment create api-latency --target local-api --duration 30s --fault latency --delay 200ms
```

The definition is saved to `.chaos/experiments/api-latency.yaml`:

```yaml
version: 1
name: api-latency
target: local-api
duration: 30s
fault:
  type: latency
  delay: 200ms
```

An error-rate definition uses `--fault error-rate --probability 0.1`. The
probability is a decimal from greater than zero through 1. Experiment duration
is limited to 5 minutes; latency delay is limited to 10 seconds.

`chaos experiment validate NAME` checks the YAML, limits, and referenced target.
`chaos experiment plan NAME` shows the selected project, target URL, fault
parameters, duration, request budgets, validated scope, and checks that were
not performed. It does not check service reachability and makes no network
requests.
`chaos experiment run NAME` asks for confirmation, then starts a temporary
loopback-only proxy for the configured endpoint. Send GET or HEAD requests to
the printed proxy URL to exercise the fault. The target's normal traffic is not
redirected, and other HTTP methods are rejected. Runs stop at the definition's
duration limit, on Ctrl+C or SIGTERM, or with `chaos experiment stop` from
another terminal. Use `--yes` only when explicitly confirming a run from a
script.

If the process is forcibly terminated, `chaos experiment stop` removes version-2
run state only after acquiring the operating-system run lock, which confirms no
Chaos Lab run still owns it. The run log is retained. Older version-1 state is
preserved because it cannot be verified with this lock; inspect that process
before removing its state file manually.

Example workflow:

```sh
chaos experiment run api-latency
# In another terminal, copy the printed proxy URL:
curl -i 'http://127.0.0.1:PORT/RANDOM-PROXY-PATH'
chaos experiment stop
```

The printed URL contains a temporary random path. Copy it exactly. The proxy
maps every accepted request to the target endpoint saved in the experiment.
Each run allows at most 1,000 requests total, 20 requests in any rolling second,
and 32 concurrent requests. Exceeding the total budget returns HTTP 503;
exceeding the rate budget returns HTTP 429. Either budget stops the run. The
concurrency cap also returns HTTP 503 but does not stop the run. Rejections
carry `X-ChaosLab-Rejected`. Requests with a body or an unsupported method are
also rejected.

Each run writes a timestamped log under `.chaos/logs/` with its start, stop
reason, request counts, injected-fault count, and upstream errors. The active
run control state is kept under `.chaos/state/` and removed when the run ends.
Chaos Lab ensures `.chaos/.gitignore` excludes those runtime-only directories,
adding only missing entries while preserving any existing rules.
The log records at most the first five individual fault injections and includes
the complete injection total in its finish event.
