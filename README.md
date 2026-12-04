# Chaos Lab

Chaos Lab is a local-first Go CLI for defining and running bounded chaos experiments against explicitly selected local HTTP services. It applies faults only to requests you deliberately send through its temporary loopback proxy; it does not redirect a service's normal traffic.

The project is open source and intended to grow through community contributions. The current implementation focuses on safe local HTTP experiments and a clear preview-before-run workflow.

## What it supports

- Project-local target and experiment definitions in YAML.
- Latency and probabilistic HTTP 503 faults.
- Read-only validation and experiment plan previews.
- A temporary proxy bound to IPv4 loopback, with authenticated stop control.
- A guided terminal menu as well as direct CLI commands.
- Local run logs and cleanup on normal exit, Ctrl+C, or SIGTERM.

## Safety boundaries

Chaos Lab is deliberately constrained:

- Targets must use HTTP or HTTPS and resolve to `localhost` or a loopback IP address. The service is contacted only when you send a request through the run proxy.
- Each run forwards only GET and HEAD requests, without request bodies, to the exact endpoint saved in the target definition. Additional paths or query parameters on the proxy URL do not expand the target scope.
- A run lasts no more than 5 minutes and allows at most 1,000 requests total, 20 requests in any rolling second, and 32 concurrent requests. Exceeding the total or rate limit stops the run; the concurrency limit rejects the extra request.
- Starting a run requires interactive confirmation. Use `--yes` only when you intend to confirm a run from a script.
- Planning and validation do not contact the target or apply a fault.

## Requirements

- Go 1.27.1 or later to install or develop from source.
- A local HTTP service that you control for experiments.

Docker is optional. See [DOCKER.md](DOCKER.md) for container usage and its current networking limitation.

## Install

Install the latest release with Go:

```sh
go install github.com/HobiqoraLabs/ChaosLab/cmd/chaos@latest
```

Or download a prebuilt archive for Linux, macOS, or Windows from
[Releases](https://github.com/HobiqoraLabs/ChaosLab/releases) and verify it
against `checksums.txt`. From a checkout of this repository, use
`go install ./cmd/chaos`.

Make sure Go's install directory is on your `PATH`. See [INSTALL.md](INSTALL.md) for details and project setup.

## Quick start

Start a local HTTP service you control, then initialize a Chaos Lab project. The commands below assume that service is listening at `127.0.0.1:8080` and has a `/health` endpoint.

```sh
mkdir chaos-demo
cd chaos-demo
chaos init
chaos target add local-api --url http://127.0.0.1:8080/health
chaos experiment create api-latency \
  --target local-api \
  --duration 30s \
  --fault latency \
  --delay 200ms
```

Preview the definition. This step makes no network request:

```sh
chaos experiment plan api-latency
```

Start the confirmed run in one terminal:

```sh
chaos experiment run api-latency
```

After confirming, Chaos Lab prints a temporary proxy URL. In another terminal, send a GET request to that exact URL:

```sh
curl -i 'http://127.0.0.1:PORT/RANDOM-PROXY-PATH'
```

Use the actual URL printed by Chaos Lab. Stop the run from another terminal with `chaos experiment stop`, or press Ctrl+C where the run is active. Runs also stop when their duration or request budget is reached.

For a probabilistic HTTP 503 experiment, create a definition with `--fault error-rate --probability 0.1` instead of the latency flags. The probability must be greater than 0 and no more than 1.

## Guided menu and CLI

Run `chaos` in an interactive terminal or use `chaos ui` to open the guided menu. Direct commands are useful for scripts and repeatable workflows:

```sh
chaos project show
chaos target list
chaos target show local-api
chaos experiment list
chaos experiment validate api-latency
chaos experiment plan api-latency
```

Chaos Lab discovers `.chaos/config.yaml` in the current directory or a parent directory. Pass `--project /path/to/project` to select a project explicitly.

## Development

Clone the repository, then run the CLI from source:

```sh
git clone https://github.com/HobiqoraLabs/ChaosLab.git
cd ChaosLab
go run ./cmd/chaos --help
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for Go setup, the checks CI runs, and pull request guidelines. Run the existing test suite before submitting a change:

```sh
go test ./...
```

The codebase is organized by responsibility:

- `cmd/` contains the Cobra commands and guided terminal menu.
- `internal/project/` handles project discovery and configuration.
- `internal/definition/` owns YAML schemas, validation, and persistence.
- `internal/safety/` builds read-only experiment previews.
- `internal/engine/` runs the bounded proxy, fault handling, stop control, and run state.

See [ARCHITECTURE.md](ARCHITECTURE.md), [CODEMAP.md](CODEMAP.md), and [CONFIGURATION.md](CONFIGURATION.md) for design boundaries, source-file responsibilities, and YAML formats. Contributions that preserve the explicit target scope, confirmation flow, and run limits are welcome. Please open an issue to discuss larger changes before investing in them; focused pull requests are welcome too.

## Current scope and future work

The initial implementation supports local HTTP proxy faults. Additional fault adapters, health and recovery observations, saved run history, and report exports are planned architecture areas, not features in the current CLI. See [ARCHITECTURE.md](ARCHITECTURE.md) for the package boundaries intended to support that expansion.

These areas are open for contributors. Comment on an issue to pick it up:

- [#7 Baseline, run, and recovery observations](https://github.com/HobiqoraLabs/ChaosLab/issues/7)
- [#8 Saved run history](https://github.com/HobiqoraLabs/ChaosLab/issues/8)
- [#9 Run reports as text, JSON, and Markdown](https://github.com/HobiqoraLabs/ChaosLab/issues/9)
- [#10 More HTTP fault types](https://github.com/HobiqoraLabs/ChaosLab/issues/10)

All open tasks are listed under [`help wanted`](https://github.com/HobiqoraLabs/ChaosLab/labels/help%20wanted).

## License

Chaos Lab is available under the MIT License. See [LICENSE](LICENSE).
