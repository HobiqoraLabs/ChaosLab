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

## Install a release

Install a published version without cloning the repository:

```sh
go install github.com/HobiqoraLabs/ChaosLab/cmd/chaos@latest
```

Replace `latest` with a tag such as `v0.1.0` to pin a version. Run
`chaos --version` to check what is installed.

Prebuilt archives for Linux, macOS, and Windows (amd64 and arm64) are attached
to each [release](https://github.com/HobiqoraLabs/ChaosLab/releases). Download
the archive for your platform and `checksums.txt`, then verify the archive
before extracting it:

```sh
sha256sum --ignore-missing -c checksums.txt   # macOS: shasum -a 256 --ignore-missing -c checksums.txt
```

Move the extracted `chaos` executable (`chaos.exe` on Windows) to a directory
on your `PATH`. Avoid piping an unverified script directly into a shell.
