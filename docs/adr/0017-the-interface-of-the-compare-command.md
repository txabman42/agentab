# ADR 0017: The interface of the compare command

Status: accepted (2026-12-29). [ADR 0022](0022-the-number-of-runs-goes-out-of-compare.md) removes the field `runs_factor` of `next` and the value `add_tasks_or_runs` of `next.action` (2026-12-30).

## Context

`agentab compare` is the main command. Its arguments, its text output, the fields of its JSON output, and its exit codes are the interface. The golden files fix them, and a change of the JSON fields is a breaking change after the first release. [ADR 0009](0009-the-interface-of-the-noise-command.md) has the interface of `noise`, and this command follows it where the two have the same question.

## Decision

### The arguments

```
agentab compare --baseline FILE... --candidate FILE... [--control FILE...] [--margin POINTS] [--format text|json]
```

- `--baseline`, `--candidate`, and `--control` each take one file or more: all arguments up to the next option. Each file is one execution of the eval, so more files are more runs for each task. An option can be given more than one time, and the files add up. `--baseline=FILE` is also accepted.
- `--baseline` and `--candidate` are necessary. A file with no option before it is an error: agentab does not guess the side of a file.
- `--margin POINTS`: a number from 0.1 to 100, in points, written with digits and not more than one decimal place ([ADR 0012](0012-the-verdict-rule.md)). There is no default.
- `--margin` given two times is an error, also when the two values are equal (added on 2026-12-30, **a proposal until the owner accepts it**). The margin can change the verdict from `not known` to `not different`, so agentab does not select one of two margins. It agrees with the rule for a field that is on a line of a plain file two times ([ADR 0004](0004-the-plain-format.md)). `--format` given two times keeps the last value: the format does not change the verdict.
- `--control` with no file after it is an error. A script that builds the command from a list that is empty then does not get a comparison without the control.
- `--format text` (the default) or `--format json`.
- The options can be in each order. `-h` or `--help` as the only argument prints the usage.
- The command reads its own arguments, with no `flag` package: that package stops with exit code 2 for a wrong option, and 2 is the code of `not known`.

### The exit codes

| Exit code | Meaning |
|---|---|
| 0 | `better` or `not different` |
| 1 | `worse` |
| 2 | `not known` |
| 3 | Error: wrong usage (a wrong option, a missing option, a wrong value), input that is not a comparison ([ADR 0014](0014-the-checks-between-the-sides.md)), or an error of the program ([ADR 0023](0023-an-error-of-the-program.md)) |

For an error, the standard output is empty and the standard error output has the message. For the codes 0, 1, and 2, the report is on the standard output and the standard error output is empty.

### The text output

Labels in a column of 13 characters, as in the noise report. The lines, in this order (a line is there only when it applies):

| Label | Content |
|---|---|
| `verdict` | The verdict in lower case. For `not different`: the margin. With a control: "the candidate against the control" |
| `cause` | For `not known`: the cause in words |
| `difference` | The difference in points with its sign, and the 95% interval |
| `pass rate` or `mean score` | The mean of the task means of the two versions, on the tasks that are used. `pass rate` (a percentage) when all scores are 0 or 1, `mean score` if not. With a control: the control and the candidate, and a second line with the baseline |
| `margin` | The margin in points |
| `baseline`, `candidate`, `control` | The version and the agent, when the files give them |
| `tasks` | The number of tasks that are used, and the runs with a score for each task |
| `not used` | The tasks that are in one version only, and the tasks with no score in one of the two |
| `lost runs` | The lost runs of each version, and the difference with each lost run counted against and for the candidate, with the interval and the verdict of each ([ADR 0013](0013-lost-runs-in-a-comparison.md)) |
| `noise` | How much two runs of one version differ, for each version: the share of the tasks for scores of 0 and 1, the mean difference in points if not. It gives the number of tasks with two runs or more when this is a part of the tasks |
| `drift` | With a control: the control against the baseline, with its interval |
| `quality` | The comparison quality of `docs/design.md` |
| `missing` | For `not known`: the next step and the numbers of [ADR 0015](0015-what-is-missing.md) |
| `note` | The verdict and the interval are for the kind of work that the tasks are a sample of, not only for the tasks in the files |
| `warning` | One for each warning |

Each text that comes from a file goes through the same filter as in the noise report: a character that is not printable is written in its escaped form.

### The JSON output

One object. All numbers are in the unit of the score (0.03 is 3 points) and are rounded to 6 decimal places, as in ADR 0009. A field that does not apply is `null`, not absent.

A number that is nearer to 0 than 0.0000005 reads as `0` or `-0`. So an end of the interval can read as 0 when the verdict says that the interval does not hold 0. A program takes the decision from `verdict` and `cause`. It does not calculate the decision again from the rounded numbers. (Note of 2026-12-29: a check on real data met this case, see [`validation/README.md`](../../validation/README.md). The text output gives more decimal places for such a number.)

| Field | Content |
|---|---|
| `report` | `"compare"` |
| `verdict` | `"better"`, `"worse"`, `"not different"`, or `"not known"` |
| `cause` | `null`, or for `not known`: `"same_runs"`, `"few_tasks"`, `"no_task_differs"`, `"interval_holds_0"`, `"not_confirmed"` (the interval does not hold 0, and the exact test of [ADR 0011](0011-the-interval-method.md) does not confirm it), or `"lost_runs"` |
| `candidate_compared_with` | `"baseline"`, or `"control"` when a control is given |
| `difference` | The candidate minus the version that it is compared with |
| `interval` | `level` (0.95), `low`, `high` |
| `standard_error` | The standard deviation of the task differences, divided by the root of the number of tasks. The interval does not come from this number alone ([ADR 0011](0011-the-interval-method.md)) |
| `margin` | The margin, or `null` |
| `scores_are_pass_fail` | `true` when all scores that are used are 0 or 1 |
| `baseline`, `candidate`, `control` | For each side: `agent`, `version`, `files` (as in the noise report), `mean_score` (on the tasks that are used), `runs` (`min_for_each_task`, `max_for_each_task`, `all`, `lost`, `lost_not_in_file`), and `two_runs_of_a_task` (`tasks`, `mean_difference`), which is `null` when no task has two runs. `control` is `null` when no control is given |
| `drift` | `null`, or `difference`, `interval`, and `tasks` of the control against the baseline |
| `tasks` | `used`, `with_a_difference`, `not_used_not_in_candidate`, `not_used_only_in_candidate`, `not_used_no_run_with_a_score` |
| `quality` | `"one_run"`, `"repeated_runs"`, or `"repeated_runs_and_control"`. It is `"one_run"` unless each version has two runs or more for more than half of the tasks that are used. It is not `"repeated_runs_and_control"` when the baseline has the same file or the same runs as the control or the candidate ([ADR 0021](0021-the-changes-after-the-code-review-of-m3.md)) |
| `lost_runs_counted` | `null`, or `against_the_candidate` and `for_the_candidate`, each with `difference`, `interval`, and `verdict` |
| `next` | `null` unless the verdict is `not known`. `action` (one of the four values of [ADR 0022](0022-the-number-of-runs-goes-out-of-compare.md)), `smallest_change`, `change` (the size that `tasks` refers to: the margin), `tasks` (the number of tasks in total). Each number is `null` when agentab cannot give it. The first form of this record also had `runs_factor`, a number to multiply the runs by. agentab gives no number of runs |
| `warnings` | A list of sentences |

## Consequences

- A program reads `verdict` or the exit code for the decision, and `next` for the next step.
- The text is for a person and can change. The JSON fields are the interface.
- The JSON output has no field for the level of a second interval or for many candidates. [ADR 0016](0016-many-candidates.md) would add them.
- `not_used_not_in_candidate` counts the tasks of the version that the candidate is compared with (the control when one is given).
