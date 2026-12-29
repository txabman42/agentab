# ADR 0010: The test grid of the comparison

Status: accepted (2026-12-29)

## Context

`docs/testing.md` fixes the grid and the limits of the simulation tests before a method is selected. A change of the grid or of a limit needs a decision record. This record has the changes that were made before the interval method was selected ([ADR 0011](0011-the-interval-method.md)). No result of a method on the new cells was used to write it.

There are three causes:

1. **A case that the grid did not have.** For a true difference of 0 the grid had `same` and `swapped`. In the two, the differences of the tasks are symmetric around 0. The invariant says "not better and not worse on average", which is wider. A candidate can break a small share of the tasks and be a little better on many others, with a mean difference of exactly 0. The check of the existing tools found that an interval with the normal multiplier says `better` or `worse` in 9.0% to 10.0% of such comparisons, almost all as `better`. The owner accepted this change on 2026-12-28.
2. **Places where the text can be read in two ways.** A test needs one reading.
3. **A number of the noise report that had no test against the truth.** The owner decided on 2026-12-28 that the share "3 points or more" gets a claim with a limit.

## Decision

### A new set of cells: the differences cancel without symmetry

A fifth way to make the versions differ, with the name `uneven`. Each task is drawn from one of two populations. The numbers are the pass probability of the baseline and of the candidate.

| Population | Shares of the tasks |
|---|---|
| `break5` | 5% go from 1 to 0. 20% go from 0 to 0.25. 40% stay at 1. 35% stay at 0. |
| `break2` | 2% go from 1 to 0. 8% go from 0 to 0.25. 45% stay at 1. 45% stay at 0. |

The true difference is exactly 0 in the two (-0.05 + 0.20 x 0.25, and -0.02 + 0.08 x 0.25).

The new set has all numbers of tasks, all values of the runs, and the two populations: 5 x 7 x 2 = 70 cells, with scores of 0 and 1 and no lost runs. It is a set for claim C1, with the same limit (6.0%).

The populations are those of the check that found the case. The mirror case (few tasks get right, many get a little worse) is not a separate set: an interval method that gives the same result with the sign changed when the two versions are exchanged, and when each score `s` becomes `1 - s`, has the same rates there.

### How claim C1 is counted

The count for C1 is: **the interval, from the runs with a score, does not hold 0.** This is the verdict `better` or `worse` when no margin is set and before the rule for lost runs applies.

[ADR 0018](0018-the-changes-after-the-review-of-m2.md) changed this count after the verdict got a second condition: the count is the verdict with no margin, before the rule for lost runs. It also added 68 cells to the grid.

Reasons:

- The grid says that the margin in all simulation tests is 0.05. With a margin, rule 2 of the verdict comes first: an interval that does not hold 0 and is fully inside the margin gives `not different`, not `better`. In the cells with 400 tasks and 10 runs, the interval is so narrow that this occurs for most of the intervals that do not hold 0. A valid method then gives `better` plus `worse` in less than 1% of the comparisons, and the rule "not too careful" (4.0% to 6.0%) cannot be met by any method.
- The new count is the larger number of the two, so the limit of 6.0% is not weaker. A method that passes the new count also passes the count of the verdicts with a margin.
- The rule for lost runs ([ADR 0013](0013-lost-runs-in-a-comparison.md)) can only change a verdict to `not known`. The count before that rule is again the larger number.

Claim C3 uses the verdict with the margin of 0.05, as before.

### The rule "not too careful" is for cells with no lost runs

The rule applies to cells with equal numbers of runs. A cell with lost runs does not have equal numbers of runs for each task, and the rule for lost runs gives `not known` by a rule on the data in such cells on purpose. So the rule "not too careful" applies to the main sets and to the set with a continuous score, and not to the set with lost runs.

### The continuous score is from 0 to 1

A score outside the range from 0 to 1 is an error of the input ([ADR 0004](0004-the-plain-format.md)), and that decision is later than the grid. In the cells with a continuous score, the score is the probability of the task plus normal noise with a standard deviation of 0.15, and a result below 0 becomes 0 and a result above 1 becomes 1. The true difference stays 0 in the cells of this set (`same` and `swapped`), because the two versions get the same limit.

### Details that the text left open

- **C5.** The cells are: 100 tasks, 4/4 runs, a mean of 0.30 or 0.50, the two types of task, `shifted` by 0.05 (4 cells). The number of tasks that agentab gives as necessary is calculated in each simulated comparison, also when the verdict is not `not known`.
- **C7.** The control has the same number of runs as the candidate.
- **The second run of a cell near the limit** uses the same seed as the first run. Its first 10,000 comparisons are the comparisons of the first run.

### A new claim for the noise report: C11

> **C11.** The share "3 points or more" that the noise report gives is not too low, and it is correct where the data show the noise well.

The test uses the cells and the simulated data of claim C10. In each comparison where the report gives the share, the test draws one new pair of single runs of the same tasks and notes if their mean scores differ by 3 points or more. The true share of a cell is the share of these new pairs that differ by 3 points or more. The reported share of a cell is the mean of the shares that the report gives.

The limit, in each cell with 1,000 or more comparisons where the report gives the share:

- The reported share is not more than 3.0 points below the true share.
- In the cells with 100 tasks or more and a mean of 0.30 or 0.50, the reported share is also not more than 3.0 points above the true share.

The limit was written before the test ran. What was known then: [ADR 0006](0006-the-numbers-of-the-noise-report.md) has four measured shapes outside the grid. In the shape with much noise, the reported and the true share agree (66.4% and 66.2%). In the three shapes with little noise, the reported share is too high (by 4 to 36 points), because the rule for too little variation lets only those results through where the tasks showed more noise than usual.

Why the limit has this form:

- **Too low is the direction that does harm.** A user who reads "a difference of 3 points or more in 20% of the cases" when the truth is 40% takes noise for a change. So the limit for "too low" applies in each cell.
- **Too high is the safe direction**, and it is a known property where few tasks show noise. A limit for "too high" in those cells would fail, and it would say nothing new. In the cells where each report has the numbers, the share must be correct in the two directions.
- **3.0 points** is 6 times the error of the true share of a cell (about 0.5 points with 10,000 comparisons).

## Consequences

- The grid of the comparison has 2,198 cells: 700 and 1,050 in the main sets, 70 in the new set, 240 with lost runs, 120 with a continuous score, and 18 with a change of the environment. With the 68 cells of ADR 0018 it has 2,266.
- A method is selected only if it passes the new set too.
- The share "3 points or more" has no limit for "too high" where few tasks show noise. The README and ADR 0006 state that it is too high there.
- If the test of C11 fails with this limit, the limit does not change. The owner decides what the report shows.
