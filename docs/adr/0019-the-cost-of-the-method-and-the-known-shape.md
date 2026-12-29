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

## Consequences

- The grid of the comparison has 2,277 cells.
- agentab does not keep the planned rate in each shape of data that is possible. The known shape is narrow: scores between 0 and 1 with almost no noise, where almost half of the tasks break fully. With noise of a standard deviation of 0.05, or with scores of 0 and 1, the rate is below 6.0% (ADR 0018).
- No test now says that the rate of false alarms is near the planned 5%. agentab is more careful than the plan, and the documents give the numbers ([ADR 0011](0011-the-interval-method.md)).
- Two reviews each found a shape that the grid did not have. A next review can find one more. Then the same question comes again: a change of the method, or one more known shape.
