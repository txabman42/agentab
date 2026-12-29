# ADR 0015: What is missing when the verdict is `not known`

Status: accepted (2026-12-29)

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
4. **More runs.** The variance of a task difference has two parts: the noise between runs, and the variation of the true difference between the tasks. The noise part is the mean, over the tasks, of the variance of the runs divided by their number, for the two versions together. It is known only when each version has a task with two runs or more. More runs make only the noise part smaller. agentab gives the number to multiply the runs by: `noise / (target - between - e x (1 - e))`. `target` is the largest variance of a task difference for which the condition holds with these `n` tasks and `change = margin`, and `between` is `SD^2 - noise`. The variance that the change can add is between the tasks, so more runs do not make it smaller. When `between + e x (1 - e)` is not below `target`, or when `margin x n` is not above 3.84, more runs cannot make the data sufficient, and the output says so.
5. **The next step** is one of five, and the JSON output has it as the field `next.action`:

   | Value | When |
   |---|---|
   | `give_different_runs` | The two versions have the same runs |
   | `repeat_lost_runs` | The verdict is `not known` because of the lost runs |
   | `set_margin` | The interval holds 0, or the exact test does not confirm it, and no margin is set |
   | `add_tasks_or_runs` | A margin is set, and more runs can make the data sufficient |
   | `add_tasks` | All other cases |

6. With fewer than 10 tasks, the number of tasks is 10, the minimum of [ADR 0012](0012-the-verdict-rule.md). The variation of so few tasks is not a base for a larger number.
7. When no task has a difference, `SD` is 0, and agentab gives no number.

## Evidence

Claim C5 tests item 2 (`make prove`, the test `TestTasksNecessary`). In each of the 4 cells of the claim, the median of the number of tasks that agentab gives for a margin of 5 points is 323 to 439. With that number of tasks and a true difference of 5 points, the verdict is `better` in 82.46% to 86.25% of the comparisons. The limit is 70% to 90%. With the first form of the addition: 301 to 418 tasks, and 80.65% to 83.19%.

`make prove` also runs the same procedure in the other 66 cells with 100 tasks and a true difference of 5 points, with the lower limit of 70% only. The change is found in 79.38% to 91.03% of the comparisons in the 70 cells.

Item 1 has no claim in `docs/testing.md`. The test of the review that found the first form too small ran again with the careful form (a scratch test, not in the repository, 5,000 comparisons for each step). The baseline passes all tasks, or 95% of them, and a share of the tasks goes to fail in all runs. The share moves until it is equal to the median of the number that agentab gives. A true difference of that size is then found in 85.2% to 89.5% of the comparisons, in the six shapes of the review (100 to 400 tasks, 1 to 50 runs). With the first form: 64% to 75% in the five shapes with 4 runs or more.

The first form of this decision was `2.80 x SD / root(n)` for item 1 and `2.80^2 x SD^2 / margin^2` for item 2. The review of M2 found that these numbers were too small when few tasks carry the difference. Examples from the review, with the method of that time: for a baseline that passes all of 400 tasks and a candidate that passes 99%, the output gave 586 tasks for a margin of 1 point, and the change was found in 53.1% of the cases with that number. In 4 of the 70 cells the change was found in fewer than 70% of the cases (down to 4.2%). The unit tests have the data of the review, with calculations by hand: `TestSmallestChangeAndTasksFor` in `internal/stats` and `TestNext` in `internal/compare`.

Item 4 has unit tests with calculations by hand. It has no simulation test. The number of runs is an estimate, and the output says "about".

## Consequences

- The numbers are estimates from the data of one comparison. With few tasks they change much between two comparisons.
- The number of tasks is the number in total, not the number to add.
- The number of tasks can be smaller than the number that the files have. The data can then show a change of the size of the margin, and the difference in the data is smaller than that and not sure. The output says this in words.
- For a change that is spread over the tasks, the numbers are careful: they are larger than necessary, above all with many runs for each task and a pass rate near 0 or 1. An example from the test of the review: 100 tasks with 10 runs, and a baseline that passes each run with a probability of 0.98. With no difference, agentab gives 9.4 points as the smallest change (the median). The first form gave 5.0 points, and a spread change of that size was found in 81% of the comparisons.
- For scores between 0 and 1 with little noise, and for pass rates in the middle of the range, the true number of tasks can be lower than the number that agentab gives. In the 70 cells of the test, the change is found in up to 91% of the cases, not in 80%.
- The output says "more runs" less frequently than with the first form: the variance that a change can add counts as variation between the tasks.
- The numbers do not include the exact test of ADR 0011. With fewer than about 20 tasks, that test can make a verdict less frequent than these numbers say.
