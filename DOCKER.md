# Run Chaos Lab with Docker

For direct use on your computer, install the `chaos` executable once and run
it from each project directory. See [INSTALL.md](INSTALL.md). This Docker guide
covers the optional container workflow.

The image packages the Go CLI. Compose mounts a project directory at
`/workspace`, so `.chaos/config.yaml`, targets, and experiment definitions are
saved on the host and remain available between container runs.

## Requirements

- Docker Engine or Docker Desktop
- Docker Compose v2

## Build and choose a project directory

From the Chaos Lab repository, set the host directory Chaos Lab should manage.
The default is `.chaos-workspace` inside this repository. You can choose any
directory instead.

```sh
export CHAOS_PROJECT_DIR="$HOME/chaoslab-demo"
export CHAOS_UID="$(id -u)"
export CHAOS_GID="$(id -g)"
mkdir -p "$CHAOS_PROJECT_DIR"
docker compose build chaos
```

The UID and GID settings let the container write files that remain editable by
your host user. On systems without `id`, set them to the numeric owner of the
chosen project directory, or omit them to use `1000:1000`.

## Initialize and use a project

Pass `/workspace` explicitly so every command uses the mounted project:

```sh
docker compose run --rm chaos --project /workspace init
docker compose run --rm chaos --project /workspace project show
docker compose run --rm chaos --project /workspace target add local-api --url http://localhost:8080/health
docker compose run --rm chaos --project /workspace target list
docker compose run --rm chaos --project /workspace target show local-api
docker compose run --rm chaos --project /workspace experiment create api-latency --target local-api --duration 30s --fault latency --delay 200ms
docker compose run --rm chaos --project /workspace experiment plan api-latency
```

For a guided menu, run the image with no command or explicitly use `ui`:

```sh
docker compose run --rm chaos --project /workspace
docker compose run --rm chaos --project /workspace ui
```

Use `-it` when your Compose setup does not attach a terminal by default:

```sh
docker compose run -it --rm chaos --project /workspace
```

The menu accepts numbered choices and prompts for project, target, and
experiment details. Existing command-based usage remains available.

To use another directory, change `CHAOS_PROJECT_DIR` before running Compose.
For a one-off command, you can also set it inline:

```sh
CHAOS_PROJECT_DIR="$HOME/my-service" docker compose run --rm chaos --project /workspace project show
```

## Current execution limits

The CLI can create, inspect, validate, plan, and run definitions. A run starts
a local proxy inside the process and affects only GET/HEAD requests sent to its
printed proxy URL. Compose does not publish that dynamically selected port, so
the initial Docker workflow cannot accept proxy traffic from the host. Use the
host-installed CLI for experiments against a host-local service. Target URLs
are validated locally; the service is contacted only when a request is sent
through the proxy.
