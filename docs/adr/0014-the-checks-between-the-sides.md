# ADR 0014: The checks between the baseline, the candidate, and the control

Status: accepted (2026-12-29). [ADR 0021](0021-the-changes-after-the-code-review-of-m3.md) adds the check of the baseline against the candidate when a control is given.

## Context

The input layer checks the files of one side ([ADR 0005](0005-several-files-for-one-version.md), [ADR 0008](0008-the-reader-for-inspect-ai.md)). A comparison has two or three sides, and each mistake of one side has a second form between the sides: the same file for the two versions, the same run of a runner in the two, results of different evals, scores of different scorers.

Open question 13 of `docs/design.md` asks which checks between the sides are errors and which are warnings. Open question 11 asks for the line between an error (exit code 3) and `not known` (exit code 2).

## Decision

### The line between an error and `not known`

- **An error (exit code 3, no report):** agentab cannot read the input, or the input is not the results of two versions on the same tasks with the same way to score. The user must correct the command or the files.
- **`not known` (exit code 2, with a report):** the input is a comparison, and the data cannot support a verdict. The user needs more data or different data. The report has the difference, the interval, and the cause.

### The checks

| Check | Result |
|---|---|
| A file that cannot be read, an empty file, a wrong line, a score outside 0 to 1 | Error (ADR 0004) |
| The files of one side have more than one version, agent, eval, model, or scorer | Error (ADR 0005, ADR 0008) |
| The baseline (or the control) and the candidate have no task with the same identifier | Error |
| No shared task has a run with a score in the two versions | Error |
| Two sides are logs of different evals | Error |
| Two sides have logs with a different scorer | Error |
| The control and the baseline have a different `version`, a different `agent`, or a different model | Error |
| The control and the baseline have no task with a score in the two | Error |
| The candidate has the same file as the version that it is compared with, or a run with the same identifier of the runner | `not known`, with the cause "same runs", and a warning that names the file or the number of runs |
| A control is given, and the candidate has the same file or the same run as the baseline | The same: `not known`, with the cause "same runs", and a warning |
| The baseline and the candidate have the same `version` | Warning |
| The baseline and the candidate have a different `agent` | Warning |
| A file of one side has the same runs with the same results in the same order as a file of the other side. The labels `version` and `agent` are not part of this check: a copy with a new label is the usual form of this mistake | Warning: one can be a copy of the other |
| 5% or more of the tasks of one version are not in the other version | Warning: the tasks are not used, and the difference is wrong if a version has no result for the tasks where it failed |
| The baseline and the control have the same file or the same runs | Warning. The verdict does not use the baseline when a control is given. The drift then says nothing, and the comparison quality is the one with no control |
| Fewer than 10 shared tasks, or no task with a difference | `not known` (ADR 0012) |

A check on a name applies only when the two sides give the name. A plain file has no eval, model, or scorer.

### Reasons

- **A different model between the baseline and the candidate is not a mistake.** A new model is a new version. The model check applies to the files of one side, and to the control against the baseline, because the control is the same version as the baseline.
- **The same file for the two versions gives a report, not an error.** The difference is 0 and the interval holds 0, so the report is not wrong. But the two versions must be different runs, and a comparison of runs with themselves says nothing about noise. Thus the verdict is `not known` for each such input, also with a margin and many tasks. The same applies when only a part of the runs is the same.
- **A copy by content is a warning only.** Two different runs of an agent with no noise have the same content, so agentab cannot know that a file is a copy.
- **A different eval or scorer is an error.** The tasks or the scores are then not the same measurement, and a difference has no meaning.

## Consequences

- A warning of the input of each side is also in the report of the comparison.
- agentab uses only the tasks that the two versions share. A runner that writes no line for a failed task makes its version look better, and agentab cannot know this from the files. The warning for 5% or more is the only guard. The review of M2 found this case. To count such a task as lost runs is outside the scope of M2 (tasks that the two versions do not share), and it is a question for the owner.
- The comparison quality "repeated runs" needs two runs or more for more than half of the used tasks in each version. One task with two runs does not make the quality "strong".
- When `compare` stops with an error, the warnings of the files that it did read go to the standard error output, as for `noise` (ADR 0009).
- agentab finds the same run in two sides only for a runner that gives an identifier to each run. For plain files it finds only the same file and the same content.
