# ADR 0018: The changes after the review of M2

Status: proposed

## Context

`docs/testing.md`, layer 6: a reviewer who did not write the change looks for an input for which agentab gives a confident wrong verdict, and each such input becomes a permanent test. A change of the grid needs a decision record.

The independent review of M2 found three shapes of data, not in the grid, in which the first method of [ADR 0011](0011-the-interval-method.md) said `better` or `worse` too frequently when the two versions have no difference on average. It also found that the numbers of "what is missing" were too small in some shapes. The limit of claim C1 is 6.0%.

| Shape | What the review measured |
|---|---|
| Few tasks break (1 to 0), and all others get a little better, with little noise: a score between 0 and 1, or pass and fail with 50 runs | `better` in up to 13.7% |
| Few tasks, and each task changes fully, in a direction that has a probability of 1/2 | 10.94% with 10 tasks (an exact calculation), above 6.0% for 31 numbers of tasks |
| Equal versions with a pass rate near 0 or 1, and 10 to 50 times the runs for one version | up to 7.8% |

The grid had cells near each shape, and none of them found the error: the cells where the differences cancel without symmetry have scores of 0 and 1 with much noise, the `swapped` cells have a gap of 0.10 and not of 1, and the largest ratio of runs was 4 to 1.

## Decision

### A new set of cells: the shapes of the review

68 cells with the name `review`. The two versions have no difference on average in each of them. It is a set for claim C1, with the same limit (6.0%) and the same rule for a cell near the limit. The cells come after the 2,198 cells that the grid had, so the seed of each earlier cell is the same as before.

| Shape | Cells | Values |
|---|---|---|
| `breaks`: a share `q` of the tasks goes from 1 to 0, and the others go from 0.5 to `0.5 + q / (1 - q)`. `q` is the mean number of tasks that break, divided by the number of tasks. The score is between 0 and 1. | 24 | 100, 400, and 2,000 tasks. 2, 4, 6, and 13 tasks that break on average. One run and no noise, or 4 runs and normal noise with a standard deviation of 0.02. A task that breaks has no noise. |
| `breaks01`: a share `q` goes from 1 to 0, 20 times that share goes from 0 to a pass probability of 0.05, 60% minus these two shares stay at 1, and the others stay at 0. Scores of 0 and 1. | 4 | 100 and 400 tasks. 3.8 and 4 tasks that break on average. 50 runs for each version. |
| `full`: each task goes from 0 to 1 or from 1 to 0, each with a probability of 1/2. | 12 | 10, 11, 16, 19, 24, 31, 43, 66, and 93 tasks with one run. 10, 11, and 30 tasks with 1 run for the baseline and 10 for the candidate. |
| `full` with scores that are not 0 or 1: the two scores of a task are in the last 0.001 before 0 and before 1, in a direction that has a probability of 1/2. | 10 | 22, 24, 31, 36, 43, 50, 66, 93, 137, and 204 tasks with one run. |
| Equal versions, the same pass probability for each task, many more runs for one version. | 18 | The pairs of pass probability and number of tasks: 0.99 and 400, 0.98 and 200, 0.02 and 200, 0.95 and 50, 0.90 and 40, 0.10 and 40. The runs: 50/1, 1/50, and 20/1. |

The review did not find the `full` shape with scores that are not 0 or 1. The builder found it in a check of the corrected method: the first form of the exact test was not calculated for such scores with more than 20 tasks that differ, and the interval alone gave up to 7.1% (31 tasks). These 10 cells come after all other cells, so the seed of each earlier cell is the same as before.

The values are the worst shapes of the review for each method that was a candidate: 2 tasks that break on average for the first method, 6 and 13 for an interval with a smaller weight of the added tasks, and the numbers of tasks of the `full` shape for which an interval alone is above 6.0% by the exact calculation.

### How claim C1 is counted

[ADR 0010](0010-the-test-grid-of-the-comparison.md) says: the interval, from the runs with a score, does not hold 0. That was the verdict `better` or `worse` with no margin and before the rule for lost runs.

The verdict now has a second condition, the exact test of ADR 0011. So the count for C1 is: **the verdict is `better` or `worse` when no margin is set, before the rule for lost runs applies.** The reasons of ADR 0010 stay: the margin and the rule for lost runs only take verdicts away, so this count is the larger number.

Claim C2 does not change. It is about the interval, and the exact test does not change the interval.

### Claim C5 has a lower limit in more cells

The claim and its 4 cells stay: with the number of tasks that agentab gives as necessary, the change is found in 70% to 90% of the comparisons.

`make prove` also runs the same procedure in the other 66 cells with 100 tasks and a true difference of 0.05, with the lower limit only: the change is found in 70% or more. The review found 4 of these cells below 70% with the first formula of [ADR 0015](0015-what-is-missing.md). The upper limit does not apply to these 66 cells: the formula is careful on purpose where a pass rate is near 0 or 1.

### The small set of `make check`

The small set has 22 cells of the new set: those with 40 tasks or fewer, those with 100 tasks where 2 tasks break on average, and one by the rule "each cell with a number that 100 divides". It now has 50 cells of the comparison.

## Evidence

`make prove`, 10,000 comparisons for each cell, with the method of ADR 0011:

| Shape | Cells | Rate of C1 |
|---|---|---|
| `breaks` | 24 | 0.00% to 3.82% |
| `breaks01` | 4 | 0.93% to 1.53% |
| `full` | 12 | 1.09% to 4.38% |
| `full` with scores that are not 0 or 1 | 10 | 1.75% to 4.20% |
| Equal versions, many more runs for one version | 18 | 0.02% to 1.28% |

C5 in the 70 cells: the change is found in 79.38% to 91.03% of the comparisons.

The new cells can fail. With the exact test removed from a copy of the code, 6 of the `full` cells of the small set fail (6.40% to 7.60% in 100,000 comparisons). With the exact test not calculated for scores that are not 0 or 1 (the first form), 3 of the 4 new `full` cells of the small set fail (6.50% to 7.11%). The first method of ADR 0011 fails the `breaks` cells: the review measured up to 13.7% there.

## Consequences

- The grid of the comparison has 2,266 cells.
- `make prove` takes about 3 minutes 45 seconds on the machine of the development (before: 3 minutes 13 seconds).
- The grid has no cell for each shape that is possible. The shapes of this record are those that a reviewer found in one review. The next review can find more.
