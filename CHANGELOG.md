# Changelog

All notable changes to Chaos Lab are recorded here. Versions follow
[Semantic Versioning](https://semver.org/); before 1.0.0, minor versions may
include breaking changes to the CLI or YAML formats.

## [v0.1.0] - 2026-12-04

First public release.

### Added

- `chaos init` and project discovery through `.chaos/config.yaml`, the current
  directory and its parents, or `--project`.
- Target definitions for local HTTP services, restricted to loopback hosts.
- Experiment definitions with `latency` and `error-rate` faults.
- `chaos experiment plan` read-only safety previews, interactive run
  confirmation, and bounded duration, request count, request rate, and
  concurrency.
- A local fault proxy that forwards only GET and HEAD requests to the target,
  with authenticated `chaos experiment stop` control and a project run lock.
- A guided terminal menu, `--verbose` command event logs, and private run logs.
- A Docker image definition and Compose file.
- `chaos --version`.

### Downloads

Archives for Linux, macOS, and Windows (amd64 and arm64) are attached below.
Verify them against `checksums.txt`, or install from source with
`go install github.com/HobiqoraLabs/ChaosLab/cmd/chaos@v0.1.0`.

Want to help? See [CONTRIBUTING.md](https://github.com/HobiqoraLabs/ChaosLab/blob/main/CONTRIBUTING.md)
and the issues labeled
[`help wanted`](https://github.com/HobiqoraLabs/ChaosLab/labels/help%20wanted).
