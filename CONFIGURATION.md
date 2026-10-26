# Project and experiment configuration

Chaos Lab stores configuration inside each project. These files are local and
can be committed to the project repository when they contain no secrets.

## Guided terminal menu

Run `chaos` in an interactive terminal, or run `chaos ui`, to open the numbered
menu. It guides project setup, target registration, experiment creation,
validation, and read-only plan previews. Existing subcommands remain available
for direct use and scripted workflows. The menu clearly labels fault execution
as unavailable until the execution engine is implemented.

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
validation does not make a network request.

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
parameters, duration, validated scope, and checks that were not performed. It
does not check service reachability and makes no network requests.
`chaos experiment run NAME` currently validates the same definition, then stops
with a message that execution is unavailable. No command currently injects
latency or errors.
