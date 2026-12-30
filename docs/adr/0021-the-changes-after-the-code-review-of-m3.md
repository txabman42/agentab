# ADR 0021: The changes after the code review of M3

Status: accepted (2026-12-30). The owner of the project asked for the corrections on 2026-12-29, and accepted the rules below at the gate of the milestone that made the release material.

## Context

A code review of the branches of M1, M2, and M3 found six errors. The interval, the exact test, and the grid of the simulation are not a part of them. Three findings change a rule of an earlier record, and three are errors of the code against the records.

| Finding | What agentab did |
|---|---|
| With a control, the baseline files given again as the candidate | `better` or `worse` with no warning. The number was only the drift of the baseline |
| The baseline files given again as the control | The comparison quality said "control. Strongest" |
| The same scores in a different order | The two mean scores of a task were different by a rounding error of about 1e-17. 200 tasks of this kind with a margin of 5 points gave `not different`, not `not known` |
| "The smallest change" of `agentab noise` | It was too small. The comparison could not find a change of that size in 80% of the cases |
| Lost runs as the cause of `not known` | The text could say that the difference is smaller than the margin and not sure, when it was larger and sure |
| All tasks with the same difference that is not 0 | `not known` with no statement of what is missing |

## Decision

### The baseline and the candidate are also checked when a control is given

This changes the table of [ADR 0014](0014-the-checks-between-the-sides.md).

- When a control is given and the candidate has the same file or the same run as the baseline, the verdict is `not known` with the cause `same_runs`, and a warning names the file or the number of runs. The text names the side that has the same runs.
- When one of these files is a copy by content of the other, there is a warning, as for the other sides.
- The comparison quality is "control" only when the baseline shares no file and no run with the control or with the candidate. If it does, the quality is the one of a comparison with no control. The verdict does not change when the control is the baseline: the comparison is then valid, and it has no control.

### A rounding error is not a difference

A difference of a task that is not above 0.000000001 (1e-9) is exactly 0, in the interval and in the exact test. So "no task has a difference" of [ADR 0012](0012-the-verdict-rule.md) does not depend on the order of the runs. With scores of 0 and 1 the rule changes nothing. A difference of that size is 0.0000001 points, which no output shows.

### `noise` and `compare` use one condition for "the smallest change"

This changes [ADR 0006](0006-the-numbers-of-the-noise-report.md). The noise report used 2.80 standard errors. That formula has no added tasks. The interval of [ADR 0011](0011-the-interval-method.md) got added tasks with a weight of `z^2` later, and [ADR 0015](0015-what-is-missing.md) changed the condition for `compare` only. Now the noise report uses the same condition. `S` is the sum, over the tasks, of the variance of a task difference that comes from the noise (two times the variance of the runs, divided by the number of runs), and `n` is the number of tasks:

```
smallest change = (1.959964 x root(S + 3.841459) + 0.841621 x root(S)) / n
```

With two times the runs, `S` is one half. The best case stays as it was: the candidate has the same noise and the same number of runs, and it changes each task by the same amount.

A simulation outside the repository measured how frequently the interval finds a true change of the size of the number (1,500 comparisons for each line, all tasks with the same pass probability):

| Tasks, runs, pass probability | First formula | Found in | New formula | Found in |
|---|---|---|---|---|
| 20, 10, 0.40 | 13.7 points | 5.4% | 25.6 points | 78.6% |
| 50, 10, 0.40 | 8.7 points | 38.7% | 12.4 points | 78.9% |
| 97, 4, 0.40 | 9.9 points | 68.1% | 10.9 points | 79.5% |
| 400, 4, 0.40 | 4.9 points | 80.1% | 5.0 points | 79.7% |
| 100, 10, 0.05 | 2.7 points | 5.9% | 5.1 points | 70.4% |

The last line is below 80% because the pass probability goes from 0.05 to 0.10, and the candidate then has more noise than the baseline. The number is the best case, and the candidate of that line is not the best case.

### What is missing

This changes [ADR 0015](0015-what-is-missing.md).

- agentab gives the numbers when one task or more has a difference, also when the standard deviation of the differences is 0.
- With fewer than 10 tasks, agentab gives no smallest change: so few tasks give no verdict, so they cannot show a change of any size.
- When the cause is `lost_runs` and the tasks are sufficient for the margin, the text says nothing about the size of the difference.

## Consequences

- "The smallest change" of the noise report is larger. For the 17 versions of the first data set it is 6.4 to 8.9 points (4.5 to 7.5 before), for the 12 versions of the second 1.6 to 2.1 points (1.3 to 1.9), and for the 7 versions of the third 7.3 to 7.7 points (5.3 to 5.9).
- More runs make the number smaller by less than before. It is never below `3.84 / n`: 97 tasks cannot show a change below 4.0 points with any number of runs.
- With few tasks, the number is frequently above 100 points. The text then says "more than 100 points (no change is that large)".
- No verdict on the three public data sets changes. The recorded outputs `noise_output.txt` change in the column of the smallest change only.
- The numbers do not include the exact test of ADR 0011, as in ADR 0015.

## Evidence

- `TestNoiseSmallestChangeIsTheLimitOfTheComparison`: the number of the noise report is the limit of the condition of the comparison. `TestNewNoise` and the two tests after it have calculations by hand.
- `TestARoundingErrorIsNotADifference`, `TestNextWhenAllTasksHaveTheSameDifference`, `TestLostRunsDoNotGiveAStatementAboutTheDifference`.
- The golden cases `candidate-is-baseline`, `control-is-baseline`, and `same-difference`. The two scripts `check.py` and the second implementation (`validation/checks/second.py`) calculate the numbers again.
