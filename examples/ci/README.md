# An example for a CI job

A job that compares two versions of an agent and passes or fails from the verdict of `agentab compare`.

| File | Purpose |
|---|---|
| [`compare.sh`](compare.sh) | The file to copy. It runs `agentab compare` on two folders of result files and uses the exit code. It needs a POSIX shell and the common tools `ls`, `mktemp`, `cat`, `sed`, and `rm`. |
| [`github-actions.yml`](github-actions.yml) | A job for GitHub Actions that installs agentab and runs `compare.sh`. It did not run on GitHub: agentab has no release yet. |
| [`test.sh`](test.sh) | The test of `compare.sh` with the real binary. `make check` runs it. |

## What the job does

```
sh compare.sh BASELINE_FOLDER CANDIDATE_FOLDER [MARGIN]
```

Each folder has the result files of one version, one file for each execution of the eval. Your eval makes the files. agentab does not run the agent, and it does not score a run.

| Verdict | Exit code of agentab | The job | Exit code of `compare.sh` |
|---|---|---|---|
| `better` or `not different` | 0 | passes | 0 |
| `worse` | 1 | fails | 1 |
| `not known` | 2 | fails and asks for more data: the line "missing" of the report says which data are necessary | 2 |
| none: an error | 3 | fails with the message of agentab | 3 |

## `not known` is your decision

`not known` means that the data are not sufficient for a verdict. It does not mean that the candidate is as good as the baseline. The example fails the job. With `NOT_KNOWN=pass`, the job passes and prints that it has no verdict.

With few tasks or few runs, `not known` is the usual verdict. `agentab noise` on the result files of the baseline shows the smallest change that a comparison could show, before you plan the job.

## An exit code alone is not sufficient

`compare.sh` reads the exit code and the verdict line of the report. A program that stops because of a fault that Go cannot catch (for example, no memory left) gives exit code 2 and no report, and 2 is also the code of `not known`. When the exit code and the verdict line do not agree, the job fails with exit code 3 ([ADR 0023](../../docs/adr/0023-an-error-of-the-program.md)).

## Test

```sh
make build
sh examples/ci/test.sh
```

The test runs `compare.sh` with `bin/agentab` on input files of the tests of the command: one case for each of the four exit codes, the cases of a wrong use, and two commands that are not agentab and give an exit code with no report or with a report that does not agree.
