# ADR 0015: What is missing when the verdict is `not known`

Status: proposed

## Context

`docs/design.md` says that `not known` comes with the size of change that the data can show, and with the number of tasks and runs that are necessary. The JSON output has a field that says what to do next, as numbers, for a program that acts on it. Open question 8 asks what "the number of tasks that is necessary" refers to when no margin is set. The owner accepted on 2026-12-28: more runs cannot help when the variation between the tasks is the larger part, and the output then says "more tasks".

[ADR 0006](0006-the-numbers-of-the-noise-report.md) defines the smallest change of the noise report: the true difference that a comparison finds in 80% of the cases with a 95% interval, which is 2.80 standard errors (1.959964 + 0.841621). `compare` must use the same definition.

## Decision

`SD` is the standard deviation of the task differences, and `n` is the number of tasks.

1. **The smallest change that these data can show** is `2.80 x SD / root(n)`. It uses the variation that the comparison measured, so it has the variation of the difference between the tasks in it. The number of the noise report is the best case, and this number is not.
2. **The number of tasks that is necessary** refers to the margin: `2.80^2 x SD^2 / margin^2`, to the next whole number. With that number of tasks and the same runs for each task, a comparison finds a true difference of the size of the margin in 80% of the cases.
3. **With no margin, agentab gives no number of tasks** (open question 8). A number needs a size of change, and the user did not give one. The difference in the data is not that size: a number of tasks from it would be a number from noise. The output gives the smallest change, and the next step is "set a margin".
4. **More runs.** The variance of a task difference has two parts: the noise between runs, and the variation of the true difference between the tasks. The noise part is the mean, over the tasks, of the variance of the runs divided by their number, for the two versions together. It is known only when each version has a task with two runs or more. More runs make only the noise part smaller. agentab gives the number to multiply the runs by: `noise / (target - between)`, where `target` is `n x margin^2 / 2.80^2` and `between` is `SD^2 - noise`. When `between` is not below `target`, more runs cannot make the data sufficient, and the output says so.
5. **The next step** is one of five, and the JSON output has it as the field `next.action`:

   | Value | When |
   |---|---|
   | `give_different_runs` | The two versions have the same runs |
   | `repeat_lost_runs` | The verdict is `not known` because of the lost runs |
   | `set_margin` | The interval holds 0, and no margin is set |
   | `add_tasks_or_runs` | A margin is set, and more runs can make the data sufficient |
   | `add_tasks` | All other cases |

6. With fewer than 10 tasks, the number of tasks is 10, the minimum of [ADR 0012](0012-the-verdict-rule.md). The variation of so few tasks is not a base for a larger number.
7. When no task has a difference, `SD` is 0, and agentab gives no number.

## Evidence

Claim C5 tests item 2 (`make prove`, the test `TestTasksNecessary`). In each of the 4 cells, the median of the number of tasks that agentab gives for a margin of 5 points is 266 to 389. With that number of tasks and a true difference of 5 points, the verdict is `better` in 79.45% to 81.83% of the comparisons. The limit is 70% to 90%.

Item 4 has unit tests with calculations by hand. It has no simulation test. The number of runs is an estimate, and the output says "about".

## Consequences

- The numbers are estimates from the data of one comparison. With few tasks they change much between two comparisons.
- The number of tasks is the number in total, not the number to add.
- The number of tasks can be smaller than the number that the files have. The data can then show a change of the size of the margin, and the difference in the data is smaller than that and not sure. The output says this in words.
- The normal approximation is behind these numbers. The interval of [ADR 0011](0011-the-interval-method.md) is wider for few tasks, so with fewer than about 100 tasks the true number of tasks is higher.
