# Chaos Lab architecture

Chaos Lab is a local-first Go CLI. Cobra commands parse input and call packages
that own project context, definitions, validation, safety, execution, observation,
storage, and reporting. Command handlers should stay thin and should not contain
fault-injection logic.

## Dependency flow

```text
cmd -> project context -> definition and validation -> safety -> engine
engine -> loopback HTTP proxy -> explicitly configured loopback target
cmd and engine -> local project files and run logs
future observation and run history -> local SQLite store -> report
```

Project context comes only from `.chaos/config.yaml`, the current directory and
its parents, or an explicit `--project` directory. Target names are references
to definitions within that selected project; they are never inferred from a
process, port, container, or directory name.

## Package responsibilities

- `cmd`: Cobra command tree, flags, argument validation, user-facing output, and the optional guided terminal menu. The menu uses the same project, definition, and safety packages as command mode.
- `internal/project`: project initialization, config parsing, and context lookup.
- `internal/definition`: target and experiment YAML models, validation, and file IO.
- `internal/safety`: builds read-only previews from validated project definitions; future preflight checks belong here.
- `internal/engine`: bounded experiment lifecycle and local HTTP proxy faults. The initial engine affects only GET/HEAD traffic sent to its printed loopback URL; it never redirects a target's normal traffic.
- `internal/fault` (planned): additional bounded, explicitly selected fault implementations.
- `internal/observe` (planned): baseline, run, and recovery observations.
- `internal/store` (planned): local SQLite history.
- `internal/report` (planned): local text and file exports from saved runs.

Keep package dependencies pointed inward toward small interfaces. In particular,
`cmd` should not implement targets, safety policy, fault behavior, or persistence.

## Documentation expectations

Exported Go identifiers get Go doc comments. Non-obvious internal behavior gets
short comments at the decision point. This file explains package boundaries;
`CODEMAP.md` records files and key functions, and `CONFIGURATION.md` documents
the YAML formats. Update those files when packages, commands, or schemas change.
