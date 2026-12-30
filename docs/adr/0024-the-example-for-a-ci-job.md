# ADR 0024: The example for a CI job

Status: accepted (2026-12-30). The owner of the project accepted it at the gate of the milestone that made the release material.

## Context

The exit code of `agentab compare` is its answer to a program ([ADR 0017](0017-the-interface-of-the-compare-command.md)). A team that wants a job that passes or fails from the verdict needs a start that it can copy. The example must make three decisions that a team could make incorrectly by accident:

- What the job does for `not known`.
- What the job does for an exit code that is not a verdict.
- What the job does when a program stops with exit code 2 and no report ([ADR 0023](0023-an-error-of-the-program.md)).

## Decision

1. **The example is one POSIX shell script,** `examples/ci/compare.sh`. It needs agentab and the common tools `ls`, `mktemp`, `cat`, `sed`, and `rm`. It takes two folders of result files and an optional margin.
2. **The exit code of the script is the exit code of agentab:** 0 passes, 1 (`worse`) fails, 2 (`not known`) fails, 3 (error) fails.
3. **`not known` fails the job, and the team can change that.** `not known` means that the data are not sufficient. It does not mean that the candidate is as good as the baseline. So the default must not let a candidate pass with no verdict. With `NOT_KNOWN=pass`, the job passes and prints that it has no verdict. The script points to the line "missing" of the report, which says which data are necessary.
4. **The script reads the exit code and the verdict line of the text report.** When the two do not agree, the script gives exit code 3. This catches a program that stops with exit code 2 and no report, a command that is not found, and a signal.
5. **The test of the script is a gate.** `examples/ci/test.sh` runs the script with the binary of `make build`: one case for each of the four exit codes, the cases of a wrong use, and two commands that are not agentab (exit code 2 with no report, and a report that does not agree with the exit code). `make check` and the CI of the repository run it.
6. **The job for GitHub Actions is an example with no test.** `examples/ci/github-actions.yml` installs agentab and runs the script. It cannot run before a release exists, and the file says so.

## What the example does not do

It does not run the eval, score a run, or keep results between jobs ([ADR 0001](0001-scope-ends-at-the-verdict.md)). The folders must exist before the script runs.

## Alternatives that were not selected

- **Read the JSON output.** It is the interface for a program, and its field `verdict` has no explanation in brackets. But a shell has no JSON reader, and a second tool (`jq`, Python) is one more thing that a job must install. The text report is also what a person reads in the log of the job.
- **Let `not known` pass by default.** A team with few tasks gets `not known` for almost each comparison, and a job that always fails is removed. But a default that passes hides the most important fact of the report: there is no verdict.

## Consequences

- The verdict line of the text report (`  verdict      better`) is now read by a program. The golden files fix the line, and the test of the example fails when the line changes.
- `make check` has one more gate. It adds less than one second.
