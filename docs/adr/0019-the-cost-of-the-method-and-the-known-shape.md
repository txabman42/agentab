# ADR 0019: The cost of the method in place of the floor, and the known shape above the limit

Status: accepted (2026-12-29)

## Context

Two things failed at the end of the milestone that made the comparison, and they pull in opposite directions.

1. **The rule "not too careful"** of `docs/testing.md`: in 80 cells of the grid, the rate of claim C1 must be 4.0% to 6.0%. With the method of [ADR 0011](0011-the-interval-method.md), 56 of the 80 cells are below 4.0%. No method that was tried keeps the limit of C1 in all shapes and this floor together.
2. **One known shape of data is above the limit of C1.** The second review of that milestone found it ([ADR 0018](0018-the-changes-after-the-review-of-m2.md)): `better` or `worse` in 6.05% to 7.07% of the comparisons with no difference on average, by an exact calculation. It was not a cell of the grid.

A method that is less careful fails more shapes. A method that is more careful fails the floor in more cells. One fact decides: no method keeps a limit for each possible shape of scores from 0 to 1 and still gives verdicts with 100 tasks. A method with a proof for each shape needs a difference of about 27 points with 100 tasks.

`docs/testing.md` says that a limit is not changed to make a test pass, and that a change of a limit or of the grid needs a decision record. This is that record. It is a decision at the gate of the milestone, made with the results known. It is not a correction, and the documents say so.

## Decision

### The method stays

The interval and the exact test of ADR 0011 do not change.

### The floor is replaced by a test for the cost

- The floor of 4.0% is removed from the rule "not too careful". The other part of the rule stays: in its 80 cells, the share of `not known` by a rule on the data is 0.
- The rates of the 80 cells stay in the output of `make prove`, as information.
- **A new test, for the cost of the method.** In the 70 cells with a true difference of 0.10 and 100 tasks (all values of the runs, of the mean, and of the type of task), take the share of the comparisons where the verdict is in the direction of the true difference: `better` when the candidate is better, `worse` when it is worse. The mean of these 70 shares is 70% or more.
- The line of 70% was set at the gate, before the test was written. The value that was measured then, for `better` plus `worse`, was 73.1%.

The purpose: the floor was the guard against a method that keeps C1 and is of no use. The new test is that guard in a direct form. A later change that makes the method find a true difference of 10 points clearly less frequently fails it. Claim C5 is the second guard, as before.

### The known shape is a set of cells with its own limit

A new set of cells with the name `known`, after all other cells, so that the seed of each earlier cell is the same as before.

The shape: each task goes from 1 to 0 with a probability `q`. Each other task goes from 0 to `q / (1 - q)`. One run for each version, a score between 0 and 1, and no noise. The mean difference is 0.

| Tasks | 15 | 19 | 20 | 24 | 29 | 36 | 43 | 50 | 66 | 93 | 137 |
|---|---|---|---|---|---|---|---|---|---|---|---|
| `q` | 0.455 | 0.435 | 0.470 | 0.450 | 0.460 | 0.470 | 0.475 | 0.435 | 0.420 | 0.455 | 0.470 |

These are the numbers of tasks of ADR 0018, each with the value of `q` that gives the highest rate by the exact calculation.

- **The limit of these 11 cells is 8.0%** for `better` plus `worse` with no margin, in 10,000 comparisons. The highest exact rate is 7.07%, and three standard errors of a rate of 7% in 10,000 comparisons are about 0.8 points.
- The limit of C1 (6.0%) does not apply to these cells. They have no second run with 100,000 comparisons: a rate above 8.0% is a failure.
- The limit goes up only by a decision of the owner of the project.
- The small set of `make check` has two of the cells: 15 tasks and 20 tasks.

### What the invariant promises now

The claim is: `better` plus `worse` in not more than 6.0% in each shape of the tests, with the known shapes of this record above it, at not more than 8.0%. The README and `docs/testing.md` name the shape.

## Evidence

`make prove`, with the seed constant of the grid:

| Test | Result | Limit |
|---|---|---|
| The cost of the method: the mean of 70 cells with a true difference of 0.10 and 100 tasks | found in 73.14% | 70% or more |
| The known shape, 11 cells, 10,000 comparisons for each | 5.80% to 7.61% | 8.0% |
| The 80 cells of the rule "not too careful": `not known` by a rule on the data | 0 | 0 |
| The same 80 cells: the rate of C1 (information, no limit) | 0.00% to 4.81% | |

The rates of the 11 cells of the known shape:

| Tasks | 15 | 19 | 20 | 24 | 29 | 36 | 43 | 50 | 66 | 93 | 137 |
|---|---|---|---|---|---|---|---|---|---|---|---|
| Rate in the cell | 6.94% | 6.50% | 7.61% | 6.68% | 6.21% | 6.37% | 6.65% | 6.50% | 5.82% | 6.29% | 5.80% |
| Exact rate (ADR 0018) | 6.70% | 6.26% | 7.07% | 6.34% | 6.10% | 6.48% | 6.57% | 6.32% | 6.11% | 6.05% | 5.93% |

The cell with 20 tasks is 0.54 points above its exact rate. That is 2.1 standard errors of a rate of 7.07% in 10,000 comparisons. A run of this cell with 300,000 comparisons and one more seed gives 7.09%. In that run, the verdict depends only on the number of tasks that break (a verdict for 1 to 5 and for 14 to 19 of the 20 tasks, and no verdict for 6 to 13), as in the exact calculation. So the 7.61% is the chance of the fixed seed, and it is not a second effect.

The test for the cost can fail: with a weight of three times `z^2` for the added tasks, the mean is 56.76%, and the test fails.

## Consequences

- The grid of the comparison has 2,277 cells.
- agentab does not keep the planned rate in each shape of data that is possible. The known shape: scores between 0 and 1 with almost no noise, where a third to a half of the tasks break fully. With noise of a standard deviation of 0.05, the rate is below 6.0% (ADR 0018). With scores of 0 and 1, it is below 6.0% for 100 runs or fewer for each task. The first form of this record said "almost half of the tasks" and "with scores of 0 and 1" with no limit on the runs. The review of M3 showed that the shape is wider (see "After the review of M3").
- No test now says that the rate of false alarms is near the planned 5%. agentab is more careful than the plan, and the documents give the numbers ([ADR 0011](0011-the-interval-method.md)).
- Two reviews each found a shape that the grid did not have. A next review can find one more. Then the same question comes again: a change of the method, or one more known shape.

## After the review of M3 (2026-12-29)

The review of M3 examined the extent of the known shape (findings R4-01 and R4-02). The decision of this record did not change: the method stays, the limit of the known shape is 8.0%, and the grid has the same 11 cells. Two statements about the extent were too narrow, and they are corrected in this record, in the README, and in `docs/testing.md`.

**More numbers of tasks.** The second review of M2 checked 23 numbers of tasks, and 10 of them were above 6.0%. The test `TestKnownShapeExact` now calculates the exact rate for each number of tasks from 10 to 110, with the share `q` of the tasks that break from 0.250 to 0.499 in steps of 0.001 (`make prove`). The highest rate is above 6.0% for 32 of the 101 numbers of tasks: 21 of the 51 numbers from 10 to 60, and 11 of the 50 numbers from 61 to 110. The largest is 103 tasks, and from 104 to 110 tasks the highest rate is 5.99%. The reviewer also calculated 104 to 230 tasks, with steps of 0.005 for `q`, in a scratch test: the highest rate was 5.97%. With steps of 0.0005, the reviewer found one more number of tasks above 6.0% (52 tasks), so the count of 32 depends on the step. The rates above 6.0% are 6.00% to 7.08%. The highest are 7.08% for 20 tasks (`q` = 0.469) and 6.96% for 25 tasks (`q` = 0.476). No cell of the grid has 25 tasks. For 37, 38, 44, 51, 59, and 87 tasks the highest rate is at `q` = 0.326 to 0.384, so "almost half of the tasks" was too narrow. All rates are below the limit of 8.0%.

**Scores of pass and fail with very many runs.** The evidence of ADR 0018 for scores of 0 and 1 was for 10 and 50 runs for each task. A pass rate from many runs is a score between 0 and 1 with little noise, so the shape comes back. The review measured it, in a scratch test that is not in the repository: each task breaks with probability `q` (the baseline passes all runs and the candidate fails all runs), and each other task fails all runs of the baseline and passes each run of the candidate with probability `q / (1 - q)`. For 15, 20, 24, and 36 tasks, with `q` from 0.450 to 0.470:

| Runs for each task (baseline/candidate) | `better` or `worse` |
|---|---|
| 10/10, 50/50, 100/100 | 4.60% to 5.94% |
| 200/200, 1/200 | 5.68% to 6.33%, above 6.0% for 15 and 24 tasks |
| 500/500, 1/1000 | 5.98% to 6.70% |

Each number is from 100,000 comparisons (25,000 in the last line). The numbers are from two seeds of the reviewer, and from one more seed of the builder for 100 and 200 runs. All are below the limit of 8.0%.

**A question that stays open for the owner.** A cell with 25 tasks, and cells with scores of 0 and 1 and 200 runs or more, are not in the grid. To add them changes the grid, so it is a decision of the owner. (The owner decided: see the next part.)

## After the gate of the proof on real data (2026-12-30)

The owner decided at that gate (2026-12-29) that the grid gets three cells more of the known shape, each with the limit of 8.0% in 10,000 comparisons. The limit, the method, and the 11 cells did not change.

| Cell | Tasks | `q` | Runs for each task (baseline/candidate) | Score | Rate in the cell |
|---|---|---|---|---|---|
| 2277 | 25 | 0.476 | 1/1 | between 0 and 1, no noise | 6.68% |
| 2278 | 15 | 0.455 | 200/200 | pass and fail | 6.17% |
| 2279 | 24 | 0.450 | 200/200 | pass and fail | 5.73% |

- **25 tasks** is the number of tasks with the second highest exact rate. `q` = 0.476 gives that rate, 6.96% (`TestKnownShapeExact`). The cell gives 6.68%. The difference is 1.1 standard errors of a rate of 6.96% in 10,000 comparisons.
- **The two cells with 200 runs** have the two numbers of tasks for which the review measured a rate above 6.0% with 200 runs, in the two seeds of the review (the table above: 6.16% and 6.11% for 15 tasks, 6.21% and 6.04% for 24 tasks, each from 100,000 comparisons). For 20 and 36 tasks the review measured 5.75% to 5.88%. The numbers of tasks were written in the report of the milestone before the first run of the cells. Each cell has the `q` of the cell of the grid with the same number of tasks. A task that breaks passes all runs of the baseline and fails all runs of the candidate. Each other task fails all runs of the baseline and passes each run of the candidate with a probability of `q / (1 - q)`.
- The cell with 24 tasks and 200 runs gives 5.73%. That is below the two numbers of the review, by 1.3 and 2.0 standard errors of a rate of 6.1% in 10,000 comparisons. One cell with 10,000 comparisons does not show more than this.
- **The cells are at the end of the grid,** so the index and the seed of each earlier cell are the same as before. The seed constant did not change.
- **The grid of the comparison has 2,280 cells,** and 14 of them are the known shape. Their rates are 5.73% to 7.61%.
- **`make check` did not get a new cell.** Its small set has the same two cells of the known shape: 15 and 20 tasks with one run.
- **What is still not a test of the repository:** the rates with 500 runs or more for each task, and with a much different number of runs for the two versions (the table above, up to 6.70%).
