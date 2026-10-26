# Install Chaos Lab

Install the CLI once on your computer, then run `chaos` from any project
directory. Docker is optional.

## Install from this checkout

Install Go 1.27.1 or later, then run this from the Chaos Lab repository:

```sh
go install ./cmd/chaos
```

Go installs the `chaos` executable in `GOBIN`, or in `$(go env GOPATH)/bin` when
`GOBIN` is not set. That directory must be on your `PATH`. To locate the install
directory, run:

```sh
go env GOBIN
go env GOPATH
```

If `GOBIN` is empty, add the `bin` directory under the reported `GOPATH` to your
shell's `PATH`, then open a new terminal.

## Initialize a project

Change to the project you want Chaos Lab to manage and initialize it there:

```sh
cd ~/Dev/DashPoint
chaos init
```

This creates `.chaos/config.yaml` in that project. After initialization, use
the guided terminal menu with `chaos`, or run commands such as:

```sh
chaos project show
chaos target list
chaos experiment list
```

Project context is taken from the current directory or its parents. Use
`--project /path/to/project` when you want to select a different project
explicitly.

## Update the installed CLI

After updating the Chaos Lab checkout, run `go install ./cmd/chaos` again from
its root. The new executable replaces the old one in the Go install directory.

## One-line installation

Once Chaos Lab is published at its module path, installation can also use
`go install github.com/amansinghnishad/ChaosLab/cmd/chaos@latest`. A later
release installer can download a versioned binary and verify its checksum. The
current checkout has no configured Git remote or published release, so a
public `curl` install URL is not available yet. Avoid piping an unverified
script directly into a shell.
