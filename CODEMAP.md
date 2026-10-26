# Code map

This file records the responsibility of each source file and the key functions
that form the current CLI. Update it in the same change that adds or moves code.

## CLI (`cmd/`)

| File | Responsibility |
| --- | --- |
| `chaos/main.go` | Executable entry point; starts the Cobra CLI and produces the lowercase `chaos` binary. |
| `root.go` | Creates the Cobra root command, defines `--project`, opens the guided menu for interactive no-argument use, and exits nonzero on command errors. |
| `ui.go` | Provides the terminal menu shell, entry behavior, terminal detection, shared prompts, and project status header. |
| `uiProject.go` | Guides project selection, project detail viewing, and safe initialization. |
| `uiTarget.go` | Provides guided target listing and registration. |
| `uiExperiment.go` | Provides guided experiment creation, listing, validation, and read-only plan previews. |
| `uiHelp.go` | Explains the menu, local target limits, and current execution status. |
| `projectContext.go` | `currentProject` resolves the explicit project flag or searches from the working directory. |
| `init.go` | `initCmd` creates `.chaos/config.yaml` without replacing an existing config. |
| `projectShow.go` | `projectShowCmd` prints the resolved project name, root, and config path. |
| `target.go` | Parent command for target management. |
| `targetAdd.go` | `targetAddCmd` validates and saves a loopback HTTP target. |
| `targetList.go` | `targetListCmd` lists validated target files in name order. |
| `targetShow.go` | `targetShowCmd` displays a validated target definition without contacting the service. |
| `targetShow_test.go` | Verifies target details are displayed and unknown targets return an error. |
| `experiment.go` | Parent command for experiment definitions and lifecycle. |
| `experimentCreate.go` | `experimentCreateCmd` writes a new bounded YAML definition. |
| `experimentList.go` | `experimentListCmd` lists definitions after validating them and their target references. |
| `experimentValidate.go` | `experimentValidateCmd` validates one definition and reports its plan without executing it. |
| `experimentPlan.go` | `experimentPlanCmd` displays validated scope, limits, and checks that were not performed, without contacting the target. |
| `experimentRun.go` | Validates a named definition, then reports that execution is not implemented. It never injects a fault. |
| `experimentRunTest.go` | Hidden legacy scaffold command that now returns an error instead of simulating success. |
| `experimentStop.go` | Stop-command placeholder; there is no active execution engine yet. |

## Project and definitions (`internal/`)

| File | Responsibility |
| --- | --- |
| `project/config.go` | `Init` creates the project marker; `Resolve` finds and parses it; `Config` and `Context` carry project identity. |
| `project/config_test.go` | Verifies initialization, explicit selection, parent lookup, and missing-marker behavior. |
| `definition/model.go` | `Target`, `Experiment`, and `Fault` YAML shapes; `ValidateTarget` and `ValidateExperiment` enforce supported values and limits. |
| `definition/files.go` | `SaveTarget`, `LoadTarget`, `ListTargets`, `SaveExperiment`, `ValidateExperimentFile`, and `ListExperiments` manage project-local YAML files. New definition writes use exclusive creation and do not replace existing files. |
| `definition/definition_test.go` | Verifies validation bounds and project-local definition persistence. |
| `safety/plan.go` | `BuildPlan` assembles a read-only preview from validated project, target, and experiment data. It makes no network calls. |
| `safety/plan_test.go` | Verifies that a valid definition produces a scoped preview and missing definitions are rejected. |

## Documentation

- `ARCHITECTURE.md` describes package boundaries and dependency direction.
- `CONFIGURATION.md` documents the project, target, and experiment YAML formats.
- `INSTALL.md` explains one-time host installation and project initialization.
- `DOCKER.md` describes building and running the CLI with a mounted project directory.
- `CODEMAP.md` (this file) maps source files and key functions to their roles.

## Container files

| File | Responsibility |
| --- | --- |
| `Dockerfile` | Builds the Go CLI in a multi-stage image and runs it as a non-root user. |
| `compose.yaml` | Builds/runs the CLI and mounts a host project directory at `/workspace`. |
| `.dockerignore` | Keeps local Git metadata, project definitions, binaries, and tests out of the image build context. |

## Modularity rule

Keep Cobra handlers focused on flags, arguments, and output. Put schema rules
and YAML persistence in `internal/definition`; keep project discovery in
`internal/project`. Future safety, execution, observation, storage, and reporting
belong in their own packages and should depend on small interfaces rather than
being added to command files.
