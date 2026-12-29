# ADR 0006: The numbers of the noise report

Status: accepted (2026-12-28). The formula of the smallest change is replaced by the one of [ADR 0021](0021-the-changes-after-the-code-review-of-m3.md).

## Context

`docs/design.md` describes the noise report in words. The code and the golden files need exact definitions. This record answers the open questions 7 and 9 of `docs/design.md`, and it defines "the smallest change that a comparison could show", which the `compare` command will use too.

All numbers use the tasks that are in all files and have two runs or more with a score ([ADR 0002](0002-a-lost-run-is-not-a-score.md), [ADR 0005](0005-several-files-for-one-version.md)). If no task is like that, the command gives an error: the noise needs two runs or more for each task.

## Decision

**The mean score** is the mean of the mean scores of the tasks. Each task counts one time, also when it has more runs than other tasks. The output calls it "pass rate" when all scores are 0 or 1.

**Two runs of one task.** For each task, take all pairs of its runs and the mean of the difference of their scores, without the sign. The number of the report is the mean of this over the tasks.

- With scores of 0 and 1, this is the share of the tasks where two runs give a different result. The report also gives the share of the tasks that pass in some runs and fail in others.
- With other scores, the report gives the same number as "two runs of a task differ by N points on average". It does not give the second share, which has no meaning there.

**One run against one run.** Take one run of each task as one execution of the eval, and one more run of each task as a second execution. The difference of the two mean scores is what a user sees who runs the eval two times with no change. The report gives how frequently this difference is 3 points or more, and the size that 95% of the differences are not larger than.

- With scores of 0 and 1, agentab calculates the distribution of this difference exactly from the runs in the files. The possible differences are steps of 1 divided by the number of tasks. The 95% size is the smallest step for which 95% or more of the differences are that size or less.
- With other scores, or with more than 10,000 tasks that have different scores, agentab uses a normal approximation. The output says which of the two it used.

**The smallest change that a comparison could show** is the true difference that a comparison finds in 80% of the cases, with a 95% interval, in the best case. Best case means: the candidate has the same noise and the same number of runs as this version, and it changes each task by the same amount. The first formula was 2.80 multiplied by the standard error of the difference, where the standard error comes from the variation between the runs of each task. It was too small for the interval of `compare`, and [ADR 0021](0021-the-changes-after-the-code-review-of-m3.md) has the formula of today. The report gives it for the runs in the files and for two times the runs. The real number is higher, because a real candidate is better on some tasks and worse on others.

**Too little variation.** When fewer than 3 tasks have different scores between their runs, the report does not give the numbers of "one run against one run" and "the smallest change". It says how many tasks have different scores, and that this is too few. When no task has different scores, it says that the data show no variation. This is not the same as "the agent has no noise".

## Why the rule for too little variation

Two or four runs for each task cannot show a task that changes its result in 2% of the runs. When few tasks show a change, the 95% size from the data is too small. The simulation test of claim C10 (`make prove`, 90 cells, limit 7.0%, planned share 5%) gives these results for four values of the rule. The numbers for 0, 1, and 2 come from a copy of the code with a changed constant `minMixedTasks`.

| Smallest number of tasks with different scores | Cells that fail | Largest share of new differences above the size | Cells with no limit (fewer than 1,000 comparisons with a size) |
|---|---|---|---|
| 0 (no rule) | 9 | 18.6% | 0 |
| 1 | 7 | 10.6% | 0 |
| 2 | 0 | 5.8% | 1 |
| 3 (the decision) | 0 | 5.6% | 4 |

All cells that fail have 2 runs for each task.

**The rule at 2 also passes the test. The decision for 3 is a margin by judgment, not a result of the test.** The reasons for 3:

- The distance to the limit is larger. In the grid it is 5.6% against 5.8%. In 100 more shapes outside the grid (5 to 30 tasks, and tasks where few have noise), the largest share was 5.1% with the rule at 3 and 6.0% with the rule at 2. These 100 shapes come from a simulation of the reviewer of this milestone. The builder ran it one time for each rule. It is not in the repository.
- A size from 2 tasks comes from very little data.

The cost of 3: the report gives no size more frequently. The share of the comparisons with a size, with the rule at 3 and at 2, in three cells of the grid:

| Cell | Rule at 3 | Rule at 2 |
|---|---|---|
| 50 tasks, 2 runs, mean 0.98, type `equal` | 30.9% | 57.9% |
| 100 tasks, 2 runs, mean 0.98, type `equal` | 75.3% | 90.6% |
| 50 tasks, 2 runs, mean 0.05, type `mixed` | 13.5% | 35.9% |

The owner decided for 3 at the gate of this milestone (2026-12-28). A later change to 2 is a change of the constant, of one unit test, and of the golden files with 2 tasks.

## What the tests do not cover

Claim C10 tests the 95% size. It does not test the share "3 points or more" and the smallest change against the truth. Their unit tests check the calculation only. The test of the smallest change against real comparisons is claim C5, which comes with the `compare` command.

These two numbers are estimates from the runs in the files. They are too high on average when few tasks have noise. The cause: the rule for too little variation lets a result through only when 3 tasks or more showed a change. With few such tasks, the results that pass are those where the tasks showed more noise than usual.

The same simulation outside the grid (10,000 comparisons for each shape, rule at 3) gave these means, over the comparisons where the report gives the numbers. The column of the smallest change has the first formula:

| Shape | The numbers are given in | "3 points or more": reported, true | Smallest change: reported, true |
|---|---|---|---|
| 100 tasks, 4 runs, pass probabilities from 0 to 1 | 100.0% | 66.4%, 66.2% | 8.1, 8.1 points |
| 50 tasks, 2 runs, pass probability 0.97 or 0.03 | 56.7% | 42.9%, 36.3% | 7.9, 6.8 points |
| 50 tasks, 2 runs, one task in ten with noise | 49.4% | 37.6%, 33.4% | 7.3, 6.3 points |
| 30 tasks, 2 runs, mean 0.98 | 11.2% | 92.0%, 56.4% | 12.0, 7.2 points |

The direction is: the noise looks larger than it is. A user then asks for more runs than necessary. That is the safe direction, but the numbers are not exact there. The rule at 2 does not remove this (for the second shape it gives 45.0% reported against 36.2% true).

## Consequences

- A team with a high pass rate and few runs gets a report with no size. That is correct: the data cannot show it. More runs for each task, or more tasks, give the size.
- The number "3 points" is fixed. It is the size of difference that teams frequently take as real.
- The smallest change uses the normal distribution and a best case. It is a lower limit for planning, not a result. The `compare` command must use the same definition, and its tests must check it (claim C5).
- With very few tasks, the calculation of the smallest change gives more than 100 points, and no mean score can change by more than 100 points. The text output then says "more than 100 points (no change is that large)". The JSON output keeps the number.
- A claim with a limit for the share "3 points or more" is not in `docs/testing.md`. The owner decided at the gate of this milestone (2026-12-28) that the next milestone adds it to the simulation test. Until then, the limit that this section states applies.
- For scores that are not 0 or 1, the numbers of "one run against one run" are an approximation that the simulation test does not cover.
