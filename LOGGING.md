# Command logs

Chaos Lab sends logs to standard error so command results remain clean on
standard output and can be redirected or piped independently.

- Command failures are always written with a timestamp, severity, command path,
  and error message. Failed commands exit with a nonzero status.
- Errors handled inside the guided menu are also written to standard error with
  the menu action and error details, while a readable message remains on screen.
- Add `--verbose` to log command start and successful completion events:

  ```sh
  chaos --verbose project show
  chaos target list --verbose
  ```

- Command argument values are not copied into lifecycle logs. This avoids
  duplicating URLs and other user-provided values unnecessarily.
- Logs are currently terminal output only; Chaos Lab does not create a log file
  for ordinary commands and does not send telemetry.

Each confirmed `experiment run` also writes a timestamped event log under
`.chaos/logs/`. It records run start and finish, stop reason, total forwarded
requests, injected faults, and upstream errors. At most the first five
individual fault injections and first three upstream errors are logged, while
the finish event always records complete totals. The active run-control record
is stored under `.chaos/state/` while the proxy is running and removed at
shutdown. Requests rejected by the proxy's method, body, or concurrency limits
are counted in the completion summary.
