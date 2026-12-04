# Code map

This file records the responsibility of each source file and the key functions
that form the current CLI. Update it in the same change that adds or moves code.

## CLI (`cmd/`)

| File | Responsibility |
| --- | --- |
| `chaos/main.go` | Executable entry point; starts the Cobra CLI and produces the lowercase `chaos` binary. |
| `root.go` | Creates the Cobra root command, defines `--project`, `--verbose`, and `--version`, opens the guided menu for interactive no-argument use, and exits nonzero on command errors. |
| `version.go` | `buildVersion` reports the release version linked by the release workflow, the module version from `go install module@version`, or `(devel)`. |
| `commandLog.go` | Writes timestamped command failures, guided-menu errors, and optional start/completion events to stderr without recording argument values. |
| `ui.go` | Provides the terminal menu shell, entry behavior, terminal detection, shared prompts, and project status header. |
| `uiProject.go` | Guides project selection, project detail viewing, and safe initialization. |
| `uiTarget.go` | Provides guided target listing and registration. |
| `uiExperiment.go` | Provides guided experiment creation, listing, validation, read-only previews, confirmed runs with Ctrl+C/SIGTERM cleanup, and stop requests. |
| `uiHelp.go` | Explains the menu, local target limits, and current execution status. |
| `projectContext.go` | `currentProject` resolves the explicit project flag or searches from the working directory. |
| `init.go` | `initCmd` creates `.chaos/config.yaml` without replacing an existing config. |
| `projectShow.go` | `projectShowCmd` prints the resolved project name, root, and config path. |
| `target.go` | Parent command for target management. |
| `targetAdd.go` | `targetAddCmd` validates and saves a loopback HTTP target. |
| `targetList.go` | `targetListCmd` lists validated target files in name order. |
| `targetShow.go` | `targetShowCmd` displays a validated target definition without contacting the service. |
| `targetShow_test.go` | Verifies target details are displayed and unknown targets return an error. |
| `version_test.go` | Verifies the linked release version takes precedence and a version is always reported. |
| `experiment.go` | Parent command for experiment definitions and lifecycle. |
| `experimentCreate.go` | `experimentCreateCmd` writes a new bounded YAML definition. |
| `experimentList.go` | `experimentListCmd` lists definitions after validating them and their target references. |
| `experimentValidate.go` | `experimentValidateCmd` validates one definition and its target reference without executing it. |
| `experimentPlan.go` | `experimentPlanCmd` displays validated scope, limits, and checks that were not performed, without contacting the target. |
| `experimentRun.go` | Confirms and starts a bounded project-local proxy run, cleans up on Ctrl+C/SIGTERM, and requires `--yes` for non-interactive runs. |
| `experimentStop.go` | Sends an authenticated stop request to the active run for the resolved project. |
| `cli_e2e_test.go` | Runs real Cobra commands in child processes and verifies project/target/experiment workflows, logs, run confirmation, proxy behavior, SIGTERM cleanup, forced-exit state recovery, stop, and guided project initialization. All fixtures use temporary folders and IPv4 loopback servers. |

## Project and definitions (`internal/`)

| File | Responsibility |
| --- | --- |
| `project/config.go` | `Init` creates the project marker; `Resolve` finds and parses it; `Config` and `Context` carry project identity. |
| `project/config_test.go` | Verifies initialization, explicit selection, parent lookup, and missing-marker behavior. |
| `definition/model.go` | `Target`, `Experiment`, and `Fault` YAML shapes; `ValidateTarget` and `ValidateExperiment` enforce supported values and limits, including fixed run request budgets. |
| `definition/files.go` | `SaveTarget`, `LoadTarget`, `ListTargets`, `SaveExperiment`, `ValidateExperimentFile`, and `ListExperiments` manage project-local YAML files. New definition writes use exclusive creation and do not replace existing files. |
| `definition/definition_test.go` | Verifies target URL scope and port boundaries, experiment duration/fault limits, YAML persistence, and no-overwrite behavior. |
| `safety/plan.go` | `BuildPlan` assembles a read-only preview from validated project, target, and experiment data. It makes no network calls. |
| `engine/run.go` | `Start` revalidates the confirmed plan and acquires a project run lock; `Run.Wait` applies bounded timing, summarizes results, and cleans up state and the lock. |
| `engine/proxy.go` | Provides the GET/HEAD-only loopback proxy, restricted forwarding, total/rate/concurrency request budgets, injected-fault sampling, and authenticated control listener. |
| `engine/state.go` | Stores private active-run state, sends authenticated stop requests, safely removes stale version-2 state after acquiring the released run lock, and excludes runtime files from Git. Older version-1 state is never removed automatically. |
| `engine/state_lock.go` and platform files | Hold an OS-managed exclusive lock for the lifetime of each run so forced process exits release ownership automatically and stale state can be distinguished from an active run. |
| `engine/engine_e2e_test.go` | Exercises loopback forwarding scope, both fault types, total/rate/concurrency request limits, request/body/method rejection, upstream failures, run expiry, active/stale lock behavior, state validation, authenticated stop, file permissions, and cleanup. |
| `safety/plan_test.go` | Verifies that a valid definition produces a scoped preview and missing definitions are rejected. |

## Documentation

- `ARCHITECTURE.md` describes package boundaries and dependency direction.
- `CONFIGURATION.md` documents the project, target, and experiment YAML formats.
- `CHANGELOG.md` records user-visible changes per release; the release workflow uses each version's section as its release notes.
- `CONTRIBUTING.md` explains Go setup, local checks, CI, and pull request guidelines.
- `INSTALL.md` explains one-time host installation and project initialization.
- `LOGGING.md` describes command error and verbose event logs.
- `DOCKER.md` describes building and running the CLI with a mounted project directory.
- `CODEMAP.md` (this file) maps source files and key functions to their roles.

## Container files

| File | Responsibility |
| --- | --- |
| `Dockerfile` | Builds the Go CLI in a multi-stage image and runs it as a non-root user. |
| `compose.yaml` | Builds/runs the CLI and mounts a host project directory at `/workspace`. |
| `.dockerignore` | Keeps local Git metadata, project definitions, binaries, and tests out of the image build context. |

## Repository automation (`.github/`)

| File | Responsibility |
| --- | --- |
| `workflows/ci.yml` | Checks formatting, verifies modules, vets, builds, and tests on Linux, macOS, and Windows (race detector on Linux and macOS), and builds the Docker image. |
| `workflows/release.yml` | On a `vX.Y.Z` tag push, tests, cross-compiles versioned archives for Linux, macOS, and Windows (amd64 and arm64), writes `checksums.txt`, and publishes a GitHub release with notes from `CHANGELOG.md`. |
| `dependabot.yml` | Opens weekly update PRs for Go modules, GitHub Actions, and Docker base images. |

## Modularity rule

Keep Cobra handlers focused on flags, arguments, and output. Put schema rules
and YAML persistence in `internal/definition`; keep project discovery in
`internal/project`. Future safety, execution, observation, storage, and reporting
belong in their own packages and should depend on small interfaces rather than
being added to command files.
