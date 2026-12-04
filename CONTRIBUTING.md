# Contributing to Chaos Lab

Thanks for helping improve Chaos Lab. Focused pull requests are welcome. For
larger changes, open an issue first so the design can be discussed before you
invest in it.

## Set up Go

Chaos Lab needs the Go version declared in `go.mod` (currently 1.27.1) or
later. Install it from [go.dev/dl](https://go.dev/dl/), then confirm:

```sh
go version
```

Clone the repository and download modules:

```sh
git clone https://github.com/HobiqoraLabs/ChaosLab.git
cd ChaosLab
go mod download
go run ./cmd/chaos --help
```

## Run the checks

Run these from the repository root before opening a pull request. CI runs the
same steps.

```sh
gofmt -l .          # must print nothing; fix with gofmt -w .
go vet ./...
go build ./...
go test ./...
```

On Linux and macOS, also run the tests with the race detector:

```sh
go test -race -count=1 ./...
```

## Platform-specific code

The project run lock has separate implementations in
`internal/engine/state_lock_unix.go`, `state_lock_windows.go`, and
`state_lock_other.go`. If you touch platform-specific files, make sure the
other targets still compile:

```sh
GOOS=windows go vet ./...
GOOS=darwin go vet ./...
GOOS=linux go vet ./...
```

Tests that check Unix file permissions are skipped on Windows, which does not
support those modes.

## Continuous integration

[`.github/workflows/ci.yml`](.github/workflows/ci.yml) runs on every pull
request and on every push to `main`:

- **Test (ubuntu-latest / macos-latest / windows-latest)**: formatting (Linux),
  `go mod verify`, `go vet`, `go build`, and `go test` (with `-race` on Linux
  and macOS).
- **Docker build**: builds the image from the `Dockerfile` without pushing it.

All four checks must pass, and one approving review is required, before a pull
request can merge into `main`.

## Releases

Maintainers publish a release by adding a `## [vX.Y.Z]` section to
[CHANGELOG.md](CHANGELOG.md), merging it, and pushing a matching tag from
`main`:

```sh
git tag -a vX.Y.Z -m "vX.Y.Z" && git push origin vX.Y.Z
```

[`.github/workflows/release.yml`](.github/workflows/release.yml) then builds the
archives and checksums and publishes the GitHub release.

## Pull request guidelines

- Keep each pull request to one logical change, and add or update tests for it.
- Add user-visible changes to an `## [Unreleased]` section at the top of
  [CHANGELOG.md](CHANGELOG.md).
- Preserve the safety boundaries described in [README.md](README.md): loopback
  targets only, GET and HEAD forwarding, the confirmation flow, and run limits.
- When you add or move source files, update [CODEMAP.md](CODEMAP.md). Update
  [ARCHITECTURE.md](ARCHITECTURE.md) or [CONFIGURATION.md](CONFIGURATION.md)
  when package boundaries or YAML formats change.

By contributing, you agree that your contributions are licensed under the
project's [LICENSE](LICENSE).
