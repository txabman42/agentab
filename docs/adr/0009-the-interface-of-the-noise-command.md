# ADR 0009: The interface of the noise command

Status: proposed (2026-12-28)

## Context

`agentab noise` is the first command that a user runs. Its arguments, its output, and its exit codes are an interface: scripts and agents will read them. This record also answers open question 11 of `docs/design.md` for this command: what is an error and what is a result.

## Decision

```
agentab noise FILE... [--format text|json]
```

- **The files** are the result files of one version: two executions or more of the same tasks, or one file with two runs or more for each task. The option can be before, between, or after the files.
- **`-h` and `--help`** print the usage and give exit code 0.
- **No other option.** The command has no option for the format of the input ([ADR 0005](0005-several-files-for-one-version.md)), for the size "3 points", or for the confidence.

**Exit codes.** 0 when the command gives a report. 3 for an error. The command gives no verdict, so it does not use the exit codes of a verdict.

**An error** means that agentab cannot give a report that it can stand behind. The message goes to the standard error output, it starts with `agentab noise:`, and the standard output stays empty. These are errors: a file that cannot be read, wrong input ([ADR 0004](0004-the-plain-format.md), [ADR 0008](0008-the-reader-for-inspect-ai.md)), the same file two times, the same run in two logs, more than one version, agent, eval, model, or scorer, a wrong option, and no task with two runs with a score.

**A warning** is a fact that can make the report wrong, where agentab cannot know. It is in the report (text and JSON), and the exit code stays 0. These are warnings: two files with the same runs, a log of a runner that did not come to its end, and runs that have an error of the runner and also a score. When the command stops with the error "no task has two runs", it also writes the warnings to the standard error output, because a warning can give the cause.

**A note** says why a number is not in the report (too little variation, [ADR 0006](0006-the-numbers-of-the-noise-report.md)).

**The text output** is for a person. Its words and its layout can change between versions. A program must read the JSON.

**The JSON output** is one object. The names of its fields are stable from the first release on.

| Field | Content |
|---|---|
| `report` | `"noise"` |
| `agent`, `version` | From the input, or `""` |
| `files[]` | `name`, `format` (`plain` or `inspect`), `runs`, `lost_runs`, `lost_runs_not_in_file` |
| `tasks` | `used`, and the tasks that are not used by reason: `not_used_one_run_with_a_score`, `not_used_no_run_with_a_score`, `not_used_not_in_all_files` |
| `runs` | `min_for_each_task`, `max_for_each_task` (runs with a score of the tasks that are used), `lost`, `lost_not_in_file` |
| `scores_are_pass_fail` | `true` when all scores are 0 or 1 |
| `mean_score` | The pass rate when the scores are 0 and 1 |
| `two_runs_of_a_task` | `mean_difference`, `tasks_with_different_scores` |
| `enough_variation` | `false` when the next two fields are `null` |
| `one_run_against_one_run` | `method` (`exact` or `normal approximation`), `share_3_points_or_more`, `size_95` |
| `smallest_change` | `runs_in_files`, `two_times_the_runs`. With very few tasks, a value can be above 1 ([ADR 0006](0006-the-numbers-of-the-noise-report.md)) |
| `notes[]`, `warnings[]` | Sentences for a person |

All numbers are in the unit of the score: 0.03 is 3 points, and a share of 0.53 is 53%. They are rounded to 6 decimal places, so that the output is the same on each type of processor.

**Text from a file does not control the terminal.** In the text output and in an error message, a character that is not printable is written in its escaped form. In the JSON output, such a character is written as `\uXXXX`, so a program reads the same text.

## Consequences

- The fields of the JSON are now a promise. A change of a name needs a new decision record after the first release.
- A user cannot change "3 points". If users ask for it, an option is a small change.
- The golden files in `cmd/agentab/testdata/noise/` fix the text, the JSON, and each error message (claim C9).
