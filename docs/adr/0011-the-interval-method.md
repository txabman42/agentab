# ADR 0011: The interval method

Status: proposed

## Context

Open question 1 of `docs/design.md`: which method gives the 95% interval of the difference. `docs/testing.md` has the grid and the limits that the method must pass. The owner decided on 2026-12-28 that the interval is a copy of the method of the Python package evalstats, and that evalstats 0.3.4 is the outside reference for the tests. The same decision says: if the method fails a cell, do not change the limit or the grid.

The first step was a run of the two functions of evalstats 0.3.4 on the grid, in Python. Result (10,000 comparisons for each cell, the cells with the same number of runs for the two versions and scores of 0 and 1):

- `bonett_price_paired_ci_multirun_shrunk` (the default): no cell of C1 above 6.0%, also in the cells where the differences cancel without symmetry. But 6 of 600 cells of C2 are above 6.0% (the highest is 6.97%), and 22 of 400 cells of C3 are above 3.2%.
- `bonett_price_paired_ci_multirun_cluster`: no cell of C1 or C2 above the limit, 15 cells of C3 above 3.2%, and 22 of 64 cells below the floor of the rule "not too careful" (the lowest is 0.34%).

So the method of evalstats, as it is, does not pass the grid.

## Decision

### The interval

For each task `i`, `d_i` is the mean score of the candidate minus the mean score of the baseline. `u_i` is the mean difference without the sign between one run of the baseline and one run of the candidate, over all pairs of one run of each version. With scores of 0 and 1, `u_i` is the share of these pairs with a different result. `n` is the number of tasks, and `z` is 1.959964.

**Part 1, the interval of evalstats (Bonett-Price for repeated runs, the "shrunk" form):**

```
size^2   = (sum of d_i^2 + 2) / (sum of u_i + 2)
centre   = (sum of d_i) / (n + 2)
variance = (sum of d_i^2 + 2 x size^2) / (n + 2) - centre^2
interval = centre -+ z x root(variance / (n + 2)), limited to the range from -1 to 1
```

The formula adds two tasks that are not real: one with a difference of `+size` and one with `-size`. Thus the variance is not near 0 when few tasks have a difference, and the interval never has zero width.

**Part 2, the range for tasks that change fully.** All values `t` with

```
(t - mean of d_i)^2 <= z^2 x |t| x (1 - |t|) / n
```

This is the range of true differences that the data cannot exclude if the whole difference came from tasks that go from fail to pass or from pass to fail. For a mean of `k / n`, it is the Wilson interval for `k` of `n` tasks. For a mean of 0, it is plus and minus `z^2 / (n + z^2)`: the known limit for "0 of n".

**The interval of agentab is the union of the two:** the lower of the two lower ends, and the higher of the two upper ends.

The reason for part 2: the interval of part 1 is symmetric around its centre. When few tasks carry the difference, the number of such tasks in a sample is far from symmetric, and one end of the interval is too near. The cells of C2 that part 1 fails are of this type (many runs, tasks of the type `mixed`, a shift that comes from few tasks). The Wilson interval is the known correction for a share.

### What is different from evalstats

1. **Part 2.** evalstats does not have it.
2. **All pairs of runs.** evalstats compares run `r` of one version with run `r` of the other, and it needs the same number of runs for the two versions. The runs of two versions have no order, so agentab uses all pairs of one run of each version. Thus the two versions can have different numbers of runs. On the cells that evalstats can read, the rates of the two forms were the same to 0.1 points.
3. **Scores between 0 and 1.** evalstats makes each score pass or fail at 0.5. agentab uses the score as it is (ADR 0004).
4. When the baseline has the same score in all runs of each task, or each task has one run, parts 1 of the two give the same numbers. The unit tests use this: their expected values come from evalstats 0.3.4.

### The multiplier and the dependencies (open question 4)

The interval uses the point of the normal distribution, 1.959964, as a constant. It needs no quantile function, so `compare` has no dependency outside the Go standard library.

The reference script in `validation/` uses the multiplier 1.96 on the standard error of the task differences. agentab gives the same difference and the same standard error as that script (the field `standard_error` of the JSON output). Its interval is not the difference plus and minus 1.96 standard errors: it is wider, and it is not symmetric around the difference.

### The credit for the source

The code of part 1 is a new implementation from the formula, not a translation of the code of evalstats. The comment of the function in `internal/stats/difference.go` and this record name the source: evalstats 0.3.4, function `bonett_price_paired_ci_multirun_shrunk`, MIT license, copyright 2026 Ian Arawjo. The package names the method after Bonett and Price. If the owner reads the code as a translation, the MIT notice of evalstats goes into the repository. This is a question for the owner at the gate.

## Evidence

### The candidates

These numbers come from a scratch program that is not in the repository (the execution folder of the project has it, with its outputs). It ran 2,180 cells with 10,000 comparisons each. Each entry is the number of cells outside the limit, and the worst cell.

| Candidate | C1 main (700) | C1 without symmetry (70) | C1 lost runs (240) | C1 continuous (120) | C2 (1,050) | C3 (700) |
|---|---|---|---|---|---|---|
| Normal multiplier on the task differences | 174, 22.7% | 21, 17.9% | 52, 13.3% | 36, 9.5% | 594, 70.4% | 189 |
| t multiplier | 42, 19.5% | 18, 14.3% | 6, 7.6% | 1, 6.3% | 408, 69.4% | 185 |
| The same number of runs for the two versions, then t | 0, 5.8% | 13, 14.3% | 0 | 0 | 387, 70.4% | 194 |
| The test that exchanges the versions (its interval) | 41, 19.5% | 18, 13.3% | 3, 7.2% | 0 | 380, 69.4% | 184 |
| Bonett-Price, the "cluster" form | 0, 5.4% | 0, 5.0% | 0, 5.2% | 0, 4.7% | 0, 5.4% | 27, 4.2% |
| Bonett-Price, the "shrunk" form (part 1 alone) | 0, 5.6% | 0, 5.3% | 0, 5.3% | 0, 5.2% | 10, 7.0% | 41, 5.3% |
| Part 1 with a lower weight for the two added tasks (1 and 0.5) | 0 | 0 | 0 | 0 | 15 and 23 | 44 and 46 |
| **Part 1 and part 2 (this decision)** | 0, 5.6% | 0, 5.3% | 0, 5.3% | 0, 5.2% | 0, 5.6% | 12, 4.0% |
| Each pair of runs as a unit (the error that the tests must find) | 608, 85.6% | 60, 88.3% | 240 | 92 | 974 | 306 |

A bootstrap over tasks did not run on the full grid. It cannot see a task that is not in the sample, as the normal multiplier cannot.

The 12 cells of C3 are the reason for the rule of the verdict `not different` in [ADR 0012](0012-the-verdict-rule.md).

### The method of this decision in the tests of the repository

`make prove` runs all 2,198 cells through the function that the command uses, with a seed constant that is different from the constant of the scratch program. Result (10,000 comparisons for each cell):

| Claim | Cells | Above the limit | Highest rate |
|---|---|---|---|
| C1, main, no difference | 700 | 0 | 5.48% |
| C1, the differences cancel without symmetry | 70 | 0 | 5.30% |
| C1, lost runs | 240 | 0 | 5.27% |
| C1, continuous score | 120 | 0 | 5.18% |
| C7, change of the environment, with a control | 18 | 0 | 4.95% |
| C2, the interval does not hold the true difference | 1,050 | 0 | 5.58% |
| C3, `not different` with a shift of 0.05 or 0.10 | 700 | 0 | 1.88% |

No cell needed the second run of the rule for a cell near the limit.

### The rule "not too careful" does not hold

In the 80 cells of the rule, the share of `not known` by a rule on the data is 0. The rate of C1 must be 4.0% to 6.0%. It is 1.32% to 5.46%:

- The 40 cells with 400 tasks: 4.09% to 5.46%. All pass.
- The 40 cells with 100 tasks: 12 are below 4.0%. Scores of 0 and 1: 2.64%, 3.19%, 3.37%, 3.82%, 3.85%, and 3.90% (all with tasks of the type `mixed` and versions that are the same). Continuous score: 1.32%, 2.46%, 2.94%, 3.38%, 3.87%, and 3.93%.

No candidate of the table passes this rule together with C1:

- Each form of Bonett-Price has cells below the floor (the "cluster" form: 33 cells, down to 0.0%).
- The candidates that pass the floor (the multipliers) fail C1 in the cells where the differences cancel without symmetry, with 10% to 18% wrong verdicts.

The cause is not a detail of one formula. A sample of 100 tasks does not have one of the tasks that break in 13% of the cases, when 2% of all tasks break. A method that keeps the invariant must make the interval wider for what the sample cannot show. Part 1 does it with the two added tasks. With 100 tasks and little noise, this addition is a large part of the variance of the mean: about 22% in the cell with 2.64% (100 tasks, 10 runs, tasks of the type `mixed`). With 400 tasks in the same cell it is about 3%. These two numbers are a calculation by hand from the formula.

**The limit and the grid did not change.** The test of the rule stays in `make prove` with the limit of `docs/testing.md`, and it fails in these 12 cells. The owner decides at the gate. The options:

1. The floor of 4.0% applies from 400 tasks. With 100 tasks, the documents say that agentab is more careful than the planned rate, with these numbers.
2. A lower floor for 100 tasks (the lowest cells are 2.64% for scores of 0 and 1, and 1.32% for a continuous score).
3. Remove the case without symmetry from the grid, and use a multiplier. This is not recommended: the invariant then fails for a candidate that breaks few tasks.
4. More work on the method, with the limits as they are.

## Consequences

- The interval is wider than the interval of the reference script for few tasks, and it is not symmetric around the difference. For the first pair of versions of the public results, the reference gives +9.0 points with +1.1 to +16.9. [`validation/README.md`](../../validation/README.md) has the numbers of agentab.
- With fewer than about 100 tasks, the verdict `better` or `worse` needs a large difference. With 100 tasks and a true difference of 10 points, agentab gives `better` or `worse` in 78% of the comparisons of the grid (the mean of 70 cells). With 50 tasks: 46%. With 20 tasks: 12%. With 10 tasks: 2%.
- One comparison of 400 tasks with 10 runs for each version takes 0.08 milliseconds (`go test -bench New400 -run '^$' ./internal/compare/`, on the machine of the development).
- The interval is for scores from 0 to 1 (ADR 0004). The range of part 2 is the widest for scores of 0 and 1, so it is careful for scores between 0 and 1.
- The method was selected with the grid. The check on real results is in `validation/`, and the check on a second data set is the work of the next milestone.
