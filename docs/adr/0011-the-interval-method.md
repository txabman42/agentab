# ADR 0011: The interval method

Status: accepted (2026-12-29)

## Context

Open question 1 of `docs/design.md`: which method gives the 95% interval of the difference. `docs/testing.md` has the grid and the limits that the method must pass. The owner decided on 2026-12-28 that the interval is a copy of the method of the Python package evalstats, and that evalstats 0.3.4 is the outside reference for the tests. The same decision says: if the method fails a cell, do not change the limit or the grid.

The first step was a run of the two functions of evalstats 0.3.4 on the grid, in Python. Result (10,000 comparisons for each cell, the cells with the same number of runs for the two versions and scores of 0 and 1):

- `bonett_price_paired_ci_multirun_shrunk` (the default): no cell of C1 above 6.0%, also in the cells where the differences cancel without symmetry. But 6 of 600 cells of C2 are above 6.0% (the highest is 6.97%), and 22 of 400 cells of C3 are above 3.2%.
- `bonett_price_paired_ci_multirun_cluster`: no cell of C1 or C2 above the limit, 15 cells of C3 above 3.2%, and 22 of 64 cells below the floor of the rule "not too careful" (the lowest is 0.34%).

So the method of evalstats, as it is, does not pass the grid.

The first form of this decision was the "shrunk" function and a second part: the Wilson range for tasks that change fully. It passed C1, C2, C3, and C7 in all cells of the grid. The independent review of M2 then found three shapes of data, not in the grid, in which that method said `better` or `worse` too frequently with no difference on average (up to 14.0%, limit 6.0%). [ADR 0018](0018-the-changes-after-the-review-of-m2.md) has the shapes. They are now cells of the grid. This record has the method that passes the grid with these cells.

## Decision

### The interval

For each task `i`, `d_i` is the mean score of the candidate minus the mean score of the baseline. `n` is the number of tasks, and `z` is 1.959964.

```
weight   = z^2 = 3.841459
centre   = (sum of d_i) / (n + weight)
variance = (sum of d_i^2 + weight) / (n + weight) - centre^2
interval = centre -+ z x root(variance / (n + weight)), limited to the range from -1 to 1
```

The formula adds tasks that are not real to the data, with a total weight of `z^2`: one half with a difference of +1 and one half with -1. Thus the variance is not near 0 when few tasks have a difference, and the interval never has zero width. The centre is nearer to 0 than the mean difference.

With a weight of 2, this is the function `bonett_price_paired_ci_multirun_cluster` of evalstats 0.3.4 (Bonett-Price for repeated runs, with the task as the unit). The weight of agentab is `z^2`, for two reasons:

- With no task that has a difference, the interval is plus and minus `z^2 / (n + z^2)`. This is the Wilson limit for "0 of n", the known answer to "no task of n changed: how large can the share of tasks that change be?".
- With a weight of 2, one shape of the review stays above the limit (see the evidence).

### The exact test

An interval that does not hold 0 gives `better` or `worse` only if an exact test confirms it. The test asks: if the two versions were exchanged on each task with a probability of 1/2, how frequently would the sum of the task differences be as far from 0 as it is, or farther? If the answer is above 0.05, the verdict is `not known`, with the cause `not_confirmed`.

The reason: the interval comes from a normal approximation. When few values of the sum are possible, the approximation is wrong. With 10 tasks that each change fully, in a direction that has a probability of 1/2, an interval with added tasks of weight 2 does not hold 0 in 10.94% of the cases, and with the weight `z^2` in up to 7.68% (16 tasks). These are exact calculations. The exact test says "0.05 or less" in not more than 5% of the cases for each number of tasks, when the differences of the tasks are symmetric around 0.

How agentab calculates it (`internal/stats/exchange.go`):

- When all scores are 0 or 1, the task differences are whole numbers of one common step. The test counts the cases for each possible sum, so it is exact for each number of tasks. When the count needs more than 20 million steps (one task with very many runs makes the common step very small), the test uses the two calculations below.
- When a score is between 0 and 1 and 20 tasks or fewer have a difference, the test makes the list of all cases.
- When a score is between 0 and 1 and more than 20 tasks have a difference, the test rounds each difference to a grid and counts the cases for each possible sum. The largest difference has 1,000 steps, or fewer when 1,000 steps need more than 20 million steps of the sum. The rounding moves a sum by not more than half a step for each task, and the test moves the sum of the data nearer to 0 by that amount. So the value is not below the exact value.
- A known limit for a sum of values with a random sign (Hoeffding) is `2 x exp(-sum^2 / (2 x sum of squares))`. When this limit is 0.05 or less, the test is confirmed with no more calculation.
- When the test cannot be calculated, the interval decides alone. This occurs when more than 20 tasks have a difference and the grid would move the sum of the data by more than 2% (for tasks that each change fully: more than about 300 tasks, with scores that are not 0 or 1 or with numbers of runs that make the count for scores of 0 and 1 too long). By the exact calculation for tasks that each change fully, the interval alone does not hold 0 in not more than 5.84% of the cases for 142 tasks or more, and in not more than 5.54% for more than 447 tasks.

The first form of the test made no calculation for scores between 0 and 1 with more than 20 tasks that differ. A check by the builder after the review found a shape above the limit for that form: tasks that each change almost fully, with scores that are not 0 or 1. With 31 tasks the rate was 7.1%. That shape is now in the grid ([ADR 0018](0018-the-changes-after-the-review-of-m2.md)).

The test is a second condition. It is not the interval, and the output shows only the interval. The test alone is not sufficient: it is valid when the differences are symmetric around 0, and the grid has cells where they are not (few tasks break and many get a little better). In those cells the interval keeps the limit.

### What is different from evalstats

1. **The weight** of the added tasks is `z^2`, not 2.
2. **The exact test.** evalstats does not have it as a condition.
3. **Different numbers of runs.** The formula uses only the mean score of each task for each version. Thus the two versions can have different numbers of runs.
4. **Scores between 0 and 1.** evalstats makes each score pass or fail at 0.5. agentab uses the score as it is (ADR 0004).
5. With a weight of 2 and scores of 0 and 1, the function of agentab gives the same numbers as evalstats. A unit test uses this: its expected values come from evalstats 0.3.4.

### The multiplier and the dependencies (open question 4)

The interval uses the point of the normal distribution, 1.959964, as a constant. It needs no quantile function. The exact test needs only sums of whole numbers. So `compare` has no dependency outside the Go standard library.

The reference script in `validation/` uses the multiplier 1.96 on the standard error of the task differences. agentab gives the same difference and the same standard error as that script (the field `standard_error` of the JSON output). Its interval is not the difference plus and minus 1.96 standard errors: it is wider, and its centre is nearer to 0.

### The credit for the source

The code of the interval is a new implementation from the formula, not a translation of the code of evalstats. The comment of the function in `internal/stats/difference.go` and this record name the source: evalstats 0.3.4, function `bonett_price_paired_ci_multirun_cluster`, MIT license, copyright 2026 Ian Arawjo. The package names the method after Bonett and Price. If the owner reads the code as a translation, the MIT notice of evalstats goes into the repository. This was a question at the gate. The decision (2026-12-29): a citation in the code and in this record, and no MIT notice, because the code is a new implementation from the formula.

## Evidence

### The candidates before the review

These numbers come from a scratch program that is not in the repository (the execution folder of the project has it, with its outputs). It ran 2,180 cells with 10,000 comparisons each. Each entry is the number of cells outside the limit, and the worst cell.

| Candidate | C1 main (700) | C1 without symmetry (70) | C1 lost runs (240) | C1 continuous (120) | C2 (1,050) | C3 (700) |
|---|---|---|---|---|---|---|
| Normal multiplier on the task differences | 174, 22.7% | 21, 17.9% | 52, 13.3% | 36, 9.5% | 594, 70.4% | 189 |
| t multiplier | 42, 19.5% | 18, 14.3% | 6, 7.6% | 1, 6.3% | 408, 69.4% | 185 |
| The same number of runs for the two versions, then t | 0, 5.8% | 13, 14.3% | 0 | 0 | 387, 70.4% | 194 |
| The test that exchanges the versions (its interval) | 41, 19.5% | 18, 13.3% | 3, 7.2% | 0 | 380, 69.4% | 184 |
| Bonett-Price, the "cluster" form (weight 2) | 0, 5.4% | 0, 5.0% | 0, 5.2% | 0, 4.7% | 0, 5.4% | 27, 4.2% |
| Bonett-Price, the "shrunk" form | 0, 5.6% | 0, 5.3% | 0, 5.3% | 0, 5.2% | 10, 7.0% | 41, 5.3% |
| The "shrunk" form with a lower weight for the two added tasks (1 and 0.5) | 0 | 0 | 0 | 0 | 15 and 23 | 44 and 46 |
| The "shrunk" form and the Wilson range (the first form of this decision) | 0, 5.6% | 0, 5.3% | 0, 5.3% | 0, 5.2% | 0, 5.6% | 12, 4.0% |
| Each pair of runs as a unit (the error that the tests must find) | 608, 85.6% | 60, 88.3% | 240 | 92 | 974 | 306 |

A bootstrap over tasks did not run on the full grid. It cannot see a task that is not in the sample, as the normal multiplier cannot.

The cells of C3 are the reason for the rule of the verdict `not different` in [ADR 0012](0012-the-verdict-rule.md).

### The candidates after the review

Each candidate ran on the 2,198 cells of the grid of that time, through the function that the command uses, and on the shapes of the review (the test of the reviewer: 834 shapes, and 911 for the last candidate, 10,000 comparisons each). The outputs are in the execution folder of the project.

| Candidate | C1, highest cell | C2, highest cell | C3, highest cell | Shapes of the review above 6.0% | "Not too careful": cells below 4.0% (of 80) | A true difference of 10 points is found with 50 and with 100 tasks |
|---|---|---|---|---|---|---|
| The first form of this decision | 5.48% | 5.58% | 1.88% | 140 of 834, up to 14.00% | 12 | 46% and 78% |
| Weight 2, with the Wilson range | 5.29% | 5.39% | 1.84% | 12 of 834, up to 11.13% | 35 | 43% and 77% |
| Weight 2, with the exact test | 5.29% | 5.51% | 1.84% | 4 of 834, up to 6.54% | 47 | 42% and 76% |
| **Weight `z^2`, with the exact test (this decision)** | 4.93% | 5.19% | 1.77% | 0 of 911, up to 5.10% | 56 | 33% and 73% |

The last column is the mean of 70 cells.

Exact calculations for the two shapes that decide (a calculation by hand and by a short script, not a simulation):

- **Each task changes fully, in a direction with a probability of 1/2.** The interval alone does not hold 0 in up to 10.94% of the cases with a weight of 2 (10 tasks), and it is above 6.0% for 31 numbers of tasks from 10 to 400. With the weight `z^2`: up to 7.68% (16 tasks), above 6.0% for 15 numbers of tasks. With a t multiplier in place of `z`: up to 6.60% (43 tasks). Thus no interval of this type keeps the limit here, and the exact test is necessary. With the exact test the rate is 5.00% or less for each number of tasks (4.10% on average from 10 to 400 tasks).
- **Few tasks break, and all others get a little better, with no noise and many tasks.** The number of tasks that break in a sample has a Poisson distribution. The worst rate of `better` plus `worse`, over all mean numbers of tasks that break: 6.89% with a weight of 2, 6.06% with 2.5, 5.68% with 3, and 5.37% with `z^2`. The exact test does not help here: the differences are not symmetric around 0. The test of a cell near the limit needs 5.5% or less in its second run, so the weight `z^2` is the smallest of these that passes with certainty.

The Wilson range of the first form is not in the method now. The review found that no cell of the grid needed it. With the weight `z^2`, the interval for "no task has a difference" is the same as that range gave.

### The method of this decision in the tests of the repository

`make prove` runs all 2,266 cells through the function that the command uses, with a seed constant that is different from the constant of the scratch program. Result (10,000 comparisons for each cell):

| Claim | Cells | Above the limit | Highest rate |
|---|---|---|---|
| C1, main, no difference | 700 | 0 | 4.93% |
| C1, the differences cancel without symmetry | 70 | 0 | 4.20% |
| C1, lost runs | 240 | 0 | 4.79% |
| C1, continuous score | 120 | 0 | 4.38% |
| C1, the shapes of the review of M2 | 68 | 0 | 4.38% |
| C7, change of the environment, with a control | 18 | 0 | 4.18% |
| C2, the interval does not hold the true difference | 1,050 | 0 | 5.19% |
| C3, `not different` with a shift of 0.05 or 0.10 | 700 | 0 | 1.77% |

No cell needed the second run of the rule for a cell near the limit.

### The rule "not too careful" does not hold

This section is the state before the gate. The decision at the gate (2026-12-29) is option 1 of the list at its end: [ADR 0019](0019-the-cost-of-the-method-and-the-known-shape.md) removes the floor and puts a test for the cost of the method in its place. The numbers of this section are the same today.

In the 80 cells of the rule, the share of `not known` by a rule on the data is 0. The rate of C1 must be 4.0% to 6.0%. It is 0.00% to 4.81%, and 56 cells are below 4.0%:

- The 40 cells with 400 tasks: 0.17% to 4.81%. 18 are below 4.0%.
- The 40 cells with 100 tasks: 0.00% to 4.08%. 38 are below 4.0%.

With the first form of this decision, 12 cells were below 4.0% (1.32% to 3.93%, all with 100 tasks). The corrections of the review made the method more careful, so this rule is further away.

No candidate of the two tables passes this rule together with C1:

- Each interval with added tasks has cells below the floor.
- The candidates that pass the floor (the multipliers) fail C1 in the cells where the differences cancel without symmetry, with 10% to 18% wrong verdicts.

The cause is not a detail of one formula. A sample of 100 tasks does not have one of the tasks that break in 13% of the cases, when 2% of all tasks break. A method that keeps the invariant must make the interval wider for what the sample cannot show. The interval does it with the added tasks. Their share of the variance is `z^2 / (Q + z^2)`, where `Q` is the sum of the squares of the task differences. By hand: with 100 tasks and a standard deviation of the task differences of 0.5, `Q` is 25 and the share is 13%. With a standard deviation of 0.1 (many runs, little noise), `Q` is 1 and the share is 79%. With 400 tasks and a standard deviation of 0.5, the share is 3.7%.

**The limit and the grid of the rule did not change.** The test of the rule stays in `make prove` with the limit of `docs/testing.md`, and it fails in these 56 cells. The owner decides at the gate. The options:

1. Accept the method, and change the rule: the documents say with numbers how careful agentab is for each number of tasks, and the floor of 4.0% is removed or applies to fewer cells.
2. Use the weight 2 with the exact test. 47 cells are below the floor, a true difference is found more frequently (see the table), and one shape of the review stays above the limit: 6.3% to 6.5% in 4 of 834 shapes, and 6.89% in the worst case by the exact calculation.
3. Remove the cases without symmetry from the grid, and use a multiplier. This is not recommended: the invariant then fails for a candidate that breaks few tasks.
4. More work on the method, with the limits as they are. A correction for the direction of the differences (their third moment) is a possible way. It is not tested.

## Consequences

- The interval is wider than the interval of the reference script, and its centre is nearer to 0 than the difference. For the first pair of versions of the public results, the reference gives +9.0 points with +1.1 to +16.9. [`validation/README.md`](../../validation/README.md) has the numbers of agentab.
- agentab is more careful than the planned rate of 5%. In the cells of the grid with no difference, `better` or `worse` comes in 1.9% of the comparisons with 100 tasks and in 3.4% with 400 tasks (the mean of the 140 cells of the main set for each number of tasks). On the public results: 1.3% and 1.8% ([`validation/README.md`](../../validation/README.md)).
- With fewer than about 100 tasks, the verdict `better` or `worse` needs a large difference. With 100 tasks and a true difference of 10 points, agentab gives `better` or `worse` in 73% of the comparisons of the grid (the mean of 70 cells). With 50 tasks: 33%. With 20 tasks: 2.5%. With 10 tasks: 0.2%.
- One comparison of 400 tasks with 10 runs for each version takes 0.09 milliseconds (`go test -bench New400 -run '^$' ./internal/compare/`, on the machine of the development). When the exact test is calculated with a grid, it adds not more than about 6 milliseconds (measured for 24 to 300 tasks that each change almost fully).
- The interval is for scores from 0 to 1 (ADR 0004). The added tasks have a difference of +1 and -1, the largest that is possible, so the interval is careful for scores between 0 and 1 with little noise.
- For scores between 0 and 1 with more than 20 tasks that differ, the exact test uses a grid, and its value can be above the exact value: 1.00 to 1.05 times for scores with noise, up to 1.43 times for tasks that change almost fully (measured by the second review on 32 inputs). A value of 0.04 can become 0.057. This costs a verdict, and it does not add one.
- **The exact test is valid only when the differences are symmetric around 0.** The second review found a shape where they are not, where the test confirms each interval, and where the interval alone is too narrow: `better` or `worse` in up to 7.07% with no difference on average (ADR 0018). The method did not change for it. The shape is a set of cells with its own limit of 8.0% ([ADR 0019](0019-the-cost-of-the-method-and-the-known-shape.md)). The method keeps the limit of C1 in each other cell of the grid, and not in each shape that is possible.
- The method was selected with the grid and with the shapes of the review. The check on real results is in `validation/`, and the check on a second data set is the work of the next milestone.
