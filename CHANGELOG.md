# Changelog

This file has each change that a user can see. The text output and the JSON fields can change before version 1.0. Such a change is in this file under "Changed", and a decision record in [`docs/adr/`](docs/adr/) gives the reason.

## 0.1.0 (not released)

The first release.

### Added

- `agentab compare`: the verdict for a candidate against a baseline on the same tasks (`better`, `worse`, `not different`, or `not known`), with the difference, a 95% interval, the cause of a `not known`, and what is missing.
- `--margin`, for the verdict `not different` and for the number of tasks that is necessary.
- `--control`, for new runs of the baseline that were made together with the runs of the candidate.
- `agentab noise`: the noise of one version.
- `--format json` for the two commands.
- Two input formats: the plain format (one JSON object for each run), and the JSON log of Inspect AI.
- The exit codes: 0 for `better` or `not different`, 1 for `worse`, 2 for `not known`, 3 for an error.
- `agentab --version`.
- Binaries for Linux and macOS (amd64 and arm64), with SHA-256 checksums. There is no binary for Windows.
- An example for a CI job, in [`examples/ci/`](examples/ci/).
- An example eval that makes result files, with its result files, in [`examples/quickstart/`](examples/quickstart/).

### Known limits

The limits in [`docs/limits.md`](docs/limits.md) are part of this release. The most important: agentab is more careful than its planned rate of false alarms, one known shape of data is above that rate, and the evidence from real results is for scores of pass and fail.
