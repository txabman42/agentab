# ADR 0006: The numbers of the noise report

Status: proposed (2026-12-28)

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

**The smallest change that a comparison could show** is the true difference that a comparison finds in 80% of the cases, with a 95% interval, in the best case. Best case means: the candidate has the same noise and the same number of runs as this version, and it changes each task by the same amount. The formula is 2.80 multiplied by the standard error of the difference, where the standard error comes from the variation between the runs of each task. The report gives it for the runs in the files and for two times the runs. The real number is higher, because a real candidate is better on some tasks and worse on others.

**Too little variation.** When fewer than 3 tasks have different scores between their runs, the report does not give the numbers of "one run against one run" and "the smallest change". It says how many tasks have different scores, and that this is too few. When no task has different scores, it says that the data show no variation. This is not the same as "the agent has no noise".

## Why the rule for too little variation

Two or four runs for each task cannot show a task that changes its result in 2% of the runs. When few tasks show a change, the 95% size from the data is too small. In the simulation test of claim C10 with the rule off, 9 of the 90 cells fail: a new pair of runs has a difference larger than the size in 7.7% to 18.6% of the comparisons, where 5% is planned. All 9 cells have 2 runs for each task. With the rule at 3 tasks, all cells pass, and the largest share is 5.6%. With the rule at 2 tasks, the lowest cell is near the limit.

## Consequences

- A team with a high pass rate and few runs gets a report with no size. That is correct: the data cannot show it. More runs for each task, or more tasks, give the size.
- The number "3 points" is fixed. It is the size of difference that teams frequently take as real.
- The smallest change uses the normal distribution and a best case. It is a lower limit for planning, not a result. The `compare` command must use the same definition, and its tests must check it (claim C5).
- For scores that are not 0 or 1, the numbers of "one run against one run" are an approximation that the simulation test does not cover.
