# ADR 0015: What is missing when the verdict is `not known`

Status: accepted (2026-12-29). [ADR 0021](0021-the-changes-after-the-code-review-of-m3.md) changes items 6 and 7, and the noise report uses the condition of this record since then. Three parts of item 4 are changes after the two reviews of M3 (2026-12-29): the upper limit of the variance, its degrees of freedom from the data, and the rule that each task must have two runs or more. They were proposals, and they have no object now: [ADR 0022](0022-the-number-of-runs-goes-out-of-compare.md) replaces item 4 and changes the table of item 5 (2026-12-30). `compare` gives no number of runs. The text about that number stays in this record as history.

## Context

`docs/design.md` says that `not known` comes with the size of change that the data can show, and with the number of tasks and runs that are necessary. The JSON output has a field that says what to do next, as numbers, for a program that acts on it. Open question 8 asks what "the number of tasks that is necessary" refers to when no margin is set. The owner accepted on 2026-12-28: more runs cannot help when the variation between the tasks is the larger part, and the output then says "more tasks".

[ADR 0006](0006-the-numbers-of-the-noise-report.md) defines the smallest change of the noise report: the true difference that a comparison finds in 80% of the cases with a 95% interval, which is 2.80 standard errors (1.959964 + 0.841621). `compare` must use the same definition.

## Decision

`SD` is the standard deviation of the task differences, `n` is the number of tasks, and `z` is 1.959964. The interval of [ADR 0011](0011-the-interval-method.md) excludes 0 when the sum of the task differences is above `z x root(Q + z^2)`, where `Q` is the sum of their squares. This sum has a standard deviation of `root(Q)`. So a comparison with `n` tasks finds a true difference of the size `change` in 80% of the cases when

```
change x n >= 1.959964 x root(n x variance + 3.841459) + 0.841621 x root(n x variance)
```

`variance` is the variance of the task differences under that true difference:

```
e        = the part of the change that is not in the data: change - |mean difference|, not below 0
variance = SD^2 + e x (1 - e)
```

The second part of the variance is there because a version that passes or fails almost all tasks gives data with almost no variance. A larger true difference then brings variance with it. The addition is the careful one: a share `e` of the tasks carries all of that part of the change (these tasks go from pass to fail in all runs). This adds `e x (1 - e)` to the variance between the tasks, and more runs do not make it smaller. A change that is spread over the tasks (each task changes a little, and the runs show it with noise) adds less: `e x (1 - e)` divided by the number of runs.

The first form of this record divided the addition by the number of runs. The second review of the comparison measured the case where few tasks carry all the change: with 4 runs or more for each task, a change of the size "the smallest change" was found in 64% to 70% of the comparisons, not in 80%. The decision at the gate of that milestone (2026-12-29) is the careful form, with no division by the runs.

1. **The smallest change that these data can show** is the smallest `change` for which the condition holds with the `n` tasks of the comparison. It uses the variation that the comparison measured, so it has the variation of the difference between the tasks in it. The number of the noise report is the best case, and this number is not. When the condition does not hold for a change of 100 points, agentab gives no number.
2. **The number of tasks that is necessary** refers to the margin: the smallest `n` for which the condition holds with `change = margin`. With that number of tasks and the same runs for each task, a comparison finds a true difference of the size of the margin in 80% of the cases or more.
3. **With no margin, agentab gives no number of tasks** (open question 8). A number needs a size of change, and the user did not give one. The difference in the data is not that size: a number of tasks from it would be a number from noise. The output gives the smallest change, and the next step is "set a margin".
4. **More runs.** (Replaced by [ADR 0022](0022-the-number-of-runs-goes-out-of-compare.md): `compare` gives no number of runs. This item is history.) The variance of a task difference has two parts: the noise between runs, and the variation of the true difference between the tasks. The noise part is the mean, over the tasks, of the variance of the runs divided by their number, for the two versions together. It is known only when each version has a task with two runs or more. More runs make only the noise part smaller. When each task has two runs or more in each version, agentab gives the number to multiply the runs by: `noise / (target - between - e x (1 - e))`. `target` is the largest variance of a task difference for which the condition holds with these `n` tasks and `change = margin`. `between` is `upper - noise`, and not below 0. `upper` is the upper limit of `SD^2`: the true variance is above it in about 2.5% of the cases. It is `SD^2 x f / c`, where `c` is the 2.5% point of the chi-square distribution with `f` degrees of freedom. The formula of Wilson and Hilferty gives it: `c / f = (1 - k - 1.959964 x root(k))^3`, with `k = 2 / (9 f)`. For differences with a normal distribution, `f` is `n - 1`. agentab uses `f = 2n / (m4 / SD^4 - (n - 3) / (n - 1))` when this is smaller than `n - 1`. `m4` is the mean of the fourth powers of the task differences minus their mean. The variance that the change can add is between the tasks, so more runs do not make it smaller. When `between + e x (1 - e)` is not below `target`, or when `margin x n` is not above 3.84, or when a task has one run in a version, agentab gives no number of runs. The output then says that it is not sure that more runs make these tasks sufficient.

   The reason for the upper limit: `SD^2` comes from the tasks of one comparison, and with much noise `between` is the difference of two numbers that are almost equal. The first form of this item used `SD^2 - noise`. The review of M3 measured that form (finding R4-03). Its example: 60 tasks with 2 runs, a baseline that passes each run with a probability of 0.5, 20% of the tasks pass all runs of the candidate, and a margin of 10 points. No number of runs is sufficient for 60 tasks of this shape. The first form gave a number in 18% of the comparisons, and a comparison with that number of runs found the difference in 65% of the cases.

   The reason for the rule of two runs for each task: with one run for some tasks, `noise` is the mean of the other tasks only. The calculation used it as the noise of all tasks. The second review of M3 measured this (finding R5-01). Its example: 70% of 100 tasks always fail and have one run. The other tasks have 2 runs, and they carry a true difference of 5 points with much variation between them. All variation then looks like noise. No number of runs is sufficient for these tasks. agentab gave a number in 22% of the comparisons, and a comparison with that number of runs found the difference in 27% of the cases.

   The reason for the degrees of freedom from the data: the variance of a sample variance is `(m4 / SD^4 - (n - 3) / (n - 1)) x SD^4 / n`, and a chi-square distribution with `f` degrees of freedom gives `2 x SD^4 / f`. With a normal distribution, `m4 / SD^4` is 3, and `f` is `n - 1`. When most task differences are exactly 0, `m4 / SD^4` is much larger, and the variance changes more between two comparisons than the normal form says. The upper limit with `n - 1` is then too low. The second review of M3 measured this (finding R5-02). Its example: 100 tasks with 2 runs, a quarter of the tasks goes from a pass probability of 0.45 to 0.65, the other tasks always fail, and the margin is 5 points. In the test, the number was too small in 3.83% of the comparisons of this shape with `f = n - 1` (the limit is 3.2%), and it is too small in 0.46% with the `f` of the data. `f` is above 2 for all data.
5. **The next step** is one of five, and the JSON output has it as the field `next.action`. (Since [ADR 0022](0022-the-number-of-runs-goes-out-of-compare.md) it is one of four: the value `add_tasks_or_runs` is removed, and its cases get `add_tasks`.)

   | Value | When |
   |---|---|
   | `give_different_runs` | The two versions have the same runs |
   | `repeat_lost_runs` | The verdict is `not known` because of the lost runs |
   | `set_margin` | The interval holds 0, or the exact test does not confirm it, and no margin is set |
   | `add_tasks_or_runs` | A margin is set, and more runs can make the data sufficient |
   | `add_tasks` | All other cases |

6. With fewer than 10 tasks, the number of tasks is 10, the minimum of [ADR 0012](0012-the-verdict-rule.md). The variation of so few tasks is not a base for a larger number. agentab gives no smallest change then: so few tasks give no verdict.
7. When no task has a difference, agentab gives no number. When all tasks have the same difference that is not 0, `SD` is 0, and agentab gives the numbers.

## Evidence

Claim C5 tests item 2 (`make prove`, the test `TestTasksNecessary`). In each of the 4 cells of the claim, the median of the number of tasks that agentab gives for a margin of 5 points is 323 to 439. With that number of tasks and a true difference of 5 points, the verdict is `better` in 82.46% to 86.25% of the comparisons. The limit is 70% to 90%. With the first form of the addition: 301 to 418 tasks, and 80.65% to 83.19%.

`make prove` also runs the same procedure in the other 66 cells with 100 tasks and a true difference of 5 points, with the lower limit of 70% only. The change is found in 79.38% to 91.03% of the comparisons in the 70 cells.

Item 1 has no claim in `docs/testing.md`. The test of the review that found the first form too small ran again with the careful form (a scratch test, not in the repository, 5,000 comparisons for each step). The baseline passes all tasks, or 95% of them, and a share of the tasks goes to fail in all runs. The share moves until it is equal to the median of the number that agentab gives. A true difference of that size is then found in 85.2% to 89.5% of the comparisons, in the six shapes of the review (100 to 400 tasks, 1 to 50 runs). With the first form: 64% to 75% in the five shapes with 4 runs or more.

The first form of this decision was `2.80 x SD / root(n)` for item 1 and `2.80^2 x SD^2 / margin^2` for item 2. The review of M2 found that these numbers were too small when few tasks carry the difference. Examples from the review, with the method of that time: for a baseline that passes all of 400 tasks and a candidate that passes 99%, the output gave 586 tasks for a margin of 1 point, and the change was found in 53.1% of the cases with that number. In 4 of the 70 cells the change was found in fewer than 70% of the cases (down to 4.2%). The unit tests have the data of the review, with calculations by hand: `TestSmallestChangeAndTasksFor` in `internal/stats` and `TestNext` in `internal/compare`.

The evidence of item 4, as it was before [ADR 0022](0022-the-number-of-runs-goes-out-of-compare.md) removed the number of runs with its tests: item 4 has two unit tests with a calculation by hand (`TestRunsFor` and `TestRunsForWhenFewTasksHaveADifference` in `internal/stats`), two golden cases (`more-runs` and `one-run-task`), and a simulation test (`TestRunsNecessary`, all shapes in `make prove`). The test has 132 shapes, each with 10,000 comparisons:

- 120 shapes: 40, 60, 100, 200, and 400 tasks, 2 and 4 runs, a margin of 10, 15, and 20 points, and four kinds of a true difference of the size of the margin. The kinds: each task changes by the margin. A share of the tasks goes from a pass probability of 0.5 to 1. Half of the tasks always pass, and the others change by two times the margin. A share of the tasks goes from 0.9 to 0.
- 4 shapes of finding R5-01: 100 and 200 tasks, 2 and 4 runs, a margin of 5 points. 70% of the tasks always fail and have one run. 20% go from 0.3 to 0.8, and 10% go from 0.7 to 0.2.
- 8 shapes of finding R5-02: 100 and 200 tasks with a margin of 5 points, 200 and 400 tasks with a margin of 3 points, 2 and 4 runs. A quarter of the tasks goes from 0.45 up by 4 times the margin, and the other tasks always fail.

The test knows the true variances of each shape. A number of runs is too small when the tasks, with that number of runs and the true variances, do not meet the condition of item 2. In 18 of the shapes (14 of the first 120, and the 4 of R5-01) no number of runs is sufficient, and each number is then too small.

The table has three forms of item 4. The first form is `SD^2 - noise`. The second form has the upper limit with `n - 1` degrees of freedom (after the first review of M3). The third form is the form of today: the degrees of freedom from the data, and the rule of two runs for each task. The numbers of the first two forms come from scratch copies of the code with the test of today.

| | First form | Upper limit with `n - 1` | Today | Limit |
|---|---|---|---|---|
| The number is too small: the highest rate of the first 120 shapes | 18.16% of the comparisons | 1.66% | 0.85% | 3.2% (the planned rate is 2.5%) |
| The same for the 4 shapes of R5-01 | 53.96% | 50.43% | 0.00% | 3.2% |
| The same for the 8 shapes of R5-02 | 14.22% | 3.83% | 0.46% | 3.2% |
| Shapes above the limit, of the 132 | 24 | 6 | 0 | 0 |
| The 18 shapes where no number of runs is sufficient: agentab gives a number in | 0.01% to 53.96% | 0.00% to 50.43% | 0.00% to 0.85% | |
| The numbers in the 180,000 comparisons of these 18 shapes | 21,376 | 10,574 | 248 | |
| A new comparison with such a number of runs finds the difference in | 50.0% | 53.1% | 42.7% (106 of 248) | |
| Shapes where a number is sufficient and agentab gives a number in 200 comparisons or more | 50 | 39 | 32 | |
| In these shapes, a new comparison with that number of runs finds the difference in | 71.18% to 99.20% | 77.59% to 100.00% | 91.63% to 100.00% | 70% or more |

The corrections do not make a number better where no number of runs is sufficient. They make such a number rare: 248 numbers in 180,000 comparisons (0.14%). A comparison with such a number of runs finds the difference in 42.7% of the cases, not in 80%. In the 3 shapes with 30 such numbers or more, the rate is 22.86% to 63.53%.

The golden case `more-runs` has data for which the three forms give three numbers: 1.1 times, 1.7 times, and 2.5 times the runs.

The number of runs is an estimate, and the output says "about".

## Consequences

The statements about the number of runs in this list are history ([ADR 0022](0022-the-number-of-runs-goes-out-of-compare.md)).

- The numbers are estimates from the data of one comparison. With few tasks they change much between two comparisons.
- The number of tasks is the number in total, not the number to add.
- The number of tasks can be smaller than the number that the files have. The data can then show a change of the size of the margin, and the difference in the data is smaller than that and not sure. The output says this in words.
- For a change that is spread over the tasks, the numbers are careful: they are larger than necessary, above all with many runs for each task and a pass rate near 0 or 1. An example from the test of the review: 100 tasks with 10 runs, and a baseline that passes each run with a probability of 0.98. With no difference, agentab gives 9.4 points as the smallest change (the median). The first form gave 5.0 points, and a spread change of that size was found in 81% of the comparisons.
- For scores between 0 and 1 with little noise, and for pass rates in the middle of the range, the true number of tasks can be lower than the number that agentab gives. In the 70 cells of the test, the change is found in up to 91% of the cases, not in 80%.
- The output gives a number of runs less frequently than with the first forms: the variance that a change can add counts as variation between the tasks, and the variation between the tasks comes from the upper limit of the variance. In the 132 shapes of the test, agentab gives a number in 1% or more of the comparisons in 46 shapes (64 shapes with the first form of item 4), and in not more than 22.85% of the comparisons of a shape (53.96%).
- When agentab gives no number of runs, more runs can be sufficient: the data do not show it. The output says "it is not sure". More tasks are always an answer.
- With one run for a task in a version, agentab gives no number of runs. This is also so when the other runs of that task are lost.
- The upper limit is an estimate. Its degrees of freedom come from the fourth powers of the differences of one comparison, and these change much between two comparisons. The test has six kinds of shapes with scores of 0 and 1. Other data can give a number that is too small more frequently.
- The number of runs has no upper limit. In the shapes where no number of runs is sufficient, the median of the numbers that agentab gives is up to 376 times the runs.
- The numbers do not include the exact test of ADR 0011. With fewer than about 20 tasks, that test can make a verdict less frequent than these numbers say.
