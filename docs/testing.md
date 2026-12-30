# How we know that agentab is right

Status: this is the method, and the repository has a test for each claim (C1 to C12). All limits hold today, and `make prove` passes ([Result today](#result-today)). Two limits are not the limits of the first plan. A decision at a gate of the project changed them, with the results known ([ADR 0019](adr/0019-the-cost-of-the-method-and-the-known-shape.md)):

- **One known shape of data is above the limit of C1.** A review found it. It is a set of 14 cells of the grid with its own limit of 8.0%, and the rates are 5.73% to 7.61%.
- **The rule "not too careful" has no floor now.** The method is more careful than the planned rate, and a test for the cost of the method is in the place of the floor.

An independent review found three shapes of data where the first method gave wrong verdicts. The method changed, and the shapes are now cells of the grid ([ADR 0018](adr/0018-the-changes-after-the-review-of-m2.md)). The checks on real data use three public data sets. The design did not see two of them ([ADR 0020](adr/0020-the-proof-on-real-data.md)).

A tool that gives verdicts must prove its verdicts. A wrong `better` costs the user more than no answer. This document lists the claims that agentab makes and the test for each one.

Rule: a claim that has no test is not in the README, or in one of its three pages, as a fact.

## The invariant

One property is more important than all others. Each change to the code must keep it, and each review must check it again:

> **When the candidate is not better and not worse on average, agentab says `better` or `worse` in not more than the planned rate (5% at the default level).**

"On average" means the mean difference over the kind of work that the tasks are a sample of. There are two ways to have a mean difference of 0, and a test must cover the two:

1. **The versions are equal on each task.**
2. **The versions differ on single tasks, but the differences cancel.** The candidate is better on some tasks and worse on others. The differences can cancel with symmetry (as many tasks get better as get worse, by the same amount) or without symmetry (few tasks break, and many get a little better). A test must cover the two.

The second case is the one that finds an error that is easy to make: a method that counts each run as if it were a new task. That method passes all tests of the first case, and it gives many false alarms in the second case. The public results show this: in the first case the two methods report a difference in 4.5% to 6.1% of the comparisons. In the second case the method with the task as the unit stays at 4.6% to 6.5%, and the method that counts runs goes up to 19% ([`unit_check_output.txt`](../validation/tau2/unit_check_output.txt)).

If a method cannot keep the invariant for some shape of data, agentab must say `not known` for that shape. It must not give a weaker verdict without notice.

## The claims

| # | Claim | Test layer |
|---|---|---|
| C1 | False alarms stay at the planned rate (the invariant, in the two cases). | Simulation, real data |
| C2 | The 95% interval misses the true difference in not more than about 5% of the cases. | Simulation |
| C3 | When the true difference is as large as the margin or larger, `not different` occurs in not more than about 2.5% of the cases. | Simulation |
| C4 | Data that cannot support a verdict give `not known`. Examples: very few tasks, all scores equal. An interval never has zero width. | Unit, simulation |
| C5 | The number of tasks that agentab says is necessary is correct: with that number, the change is found in about 80% of the cases. | Simulation |
| C6 | The numbers agree with a second implementation that does not share code. | Real data |
| C7 | With a control, the invariant holds also when the environment changed between the runs of the baseline and the runs of the candidate. | Simulation |
| C8 | A reader gives the same runs that the runner wrote. | Files made by the real runner |
| C9 | The output and the exit codes are stable. | Golden files |
| C10 | The noise report is right: the size that it gives for "95% of the differences between two single runs are below this" holds for new runs. | Simulation, real data |
| C11 | The share "3 points or more" that the noise report gives is not too low, and it is correct where the data show the noise well. | Simulation |
| C12 | Each output and each number of the README, and of the three pages that have its details, agrees with a recorded output of the binary or of the tests. | The test of the README, recorded outputs |

## The test layers

### 1. Unit tests with known answers

Each statistics function has tests with inputs and expected values that come from a source outside the code: a calculation by hand in the test comment, or a value from a known statistics package with the command that made it.

### 2. Simulation tests (the statistical proof)

The test makes data where the truth is known, runs the comparison many times, and counts how often the result is wrong.

#### How one simulated comparison is made

- The tasks are drawn new for each simulated comparison. This is necessary, because the claims are about the kind of work, not about one fixed set of tasks.
- Each task has a probability to pass for each version. The runs of a task are independent draws.
- The true difference is the mean, over all possible tasks, of the difference between the two versions. The test knows it from the construction.

#### The grid

The values are fixed here, before a method is selected. A method is selected because it passes the grid. The grid is not changed to fit a method. [ADR 0010](adr/0010-the-test-grid-of-the-comparison.md) has the changes that were made before the method was selected, with the reasons.

| Dimension | Values |
|---|---|
| Number of tasks | 10, 20, 50, 100, 400 |
| Runs for each task (baseline / candidate) | 1/1, 2/2, 4/4, 10/10, 4/1, 1/4, 4/2 |
| Mean score of the baseline (`m`) | 0.05, 0.30, 0.50, 0.90, 0.98 |
| Types of task | `equal`: each task passes with probability `m`. `mixed`: a share `c = min(m, 1 - m)` of the tasks passes with probability 0.5, a share `m - c/2` always passes, and the others always fail. |
| How the versions differ | `same`: equal on each task. `swapped`: make a second version with a gap of 0.10, then exchange the two versions on each task with probability 1/2 (true difference 0, but the versions differ on single tasks). `shifted`: a true difference of 0.025, 0.05, or 0.10. `uneven`: the differences cancel without symmetry (true difference 0). Each task is drawn from one of two populations. `break5`: 5% of the tasks go from always pass to always fail, 20% go from always fail to a pass probability of 0.25, 40% always pass, and 35% always fail. `break2`: the same with 2%, 8%, 45%, and 45%. |
| Type of score | 0 and 1; a continuous score (the probability of the task plus normal noise with a standard deviation of 0.15, limited to the range from 0 to 1) |
| Lost runs | none; each run lost with probability 0.10 in the two versions; each run lost with probability 0.20 in the candidate only |

How a gap or a shift of size `g` is made: the direction is up if `m` is 0.50 or less, and down if not. For `equal` tasks, the probability of each task moves by `g`. For `mixed` tasks, a share `g` of all tasks changes from always fail to always pass (or the reverse). In the two cases the true difference is exactly `g`.

The margin in all simulation tests is 0.05.

The sets of cells:

| Set | Cells | Used for |
|---|---|---|
| Main, no difference | tasks x runs x mean x types x (`same`, `swapped`), scores 0 and 1, no lost runs: 700 cells | C1 |
| Main, with a difference | tasks x runs x mean x types x (`shifted` by 0.025, 0.05, 0.10), scores 0 and 1, no lost runs: 1,050 cells | C2, C3 |
| The differences cancel without symmetry | tasks x runs x (`break5`, `break2`), scores 0 and 1, no lost runs: 70 cells | C1 |
| Lost runs | tasks x runs (2/2, 4/4, 4/2) x mean (0.30, 0.90) x types x (`same`, `swapped`) x the two cases with lost runs: 240 cells | C1 |
| Continuous score | tasks x runs (1/1, 4/4, 4/1) x mean (0.30, 0.90) x types x (`same`, `swapped`): 120 cells | C1 |
| The shapes of the review of M2 | Shapes with no difference on average that an independent review found outside the grid: few tasks break and all others get a little better with little noise, each task changes fully (with scores of 0 and 1, and with scores near them), and equal versions with many more runs for one version. [ADR 0018](adr/0018-the-changes-after-the-review-of-m2.md) has each cell: 68 cells | C1 |
| The known shape above the limit | No difference on average, in a shape where the method does not keep the limit of C1 ([ADR 0019](adr/0019-the-cost-of-the-method-and-the-known-shape.md)). Each task goes from 1 to 0 with a probability `q`, and each other task goes from 0 to `q / (1 - q)`, with one run, a score between 0 and 1, and no noise. 15, 19, 20, 24, 29, 36, 43, 50, 66, 93, and 137 tasks, each with the `q` from 0.420 to 0.475 that gives the highest rate by an exact calculation: 11 cells. Three cells more, at the end of the grid: 25 tasks with `q` = 0.476 in the same form, and scores of pass and fail with 200 runs for each task, for 15 tasks (`q` = 0.455) and for 24 tasks (`q` = 0.450). In these two cells, a task that breaks passes all runs of the baseline and fails all runs of the candidate, and each other task fails all runs of the baseline and passes each run of the candidate with a probability of `q / (1 - q)`: 14 cells | C1, with its own limit |
| Change of the environment | tasks (50, 100, 400) x runs 4/4 x mean (0.30, 0.90), `equal` tasks, equal versions. The runs of the candidate and of the control have a probability that is higher by 0.03, 0.05, or 0.08 than the runs of the baseline. The control has the same number of runs as the candidate: 18 cells | C7 |

#### The limits

Each cell has 10,000 simulated comparisons. A true rate of 5% is then measured with an error of about 0.2 points.

| Claim | Limit in each cell |
|---|---|
| C1 | `better` plus `worse` in not more than 6.0%. The count is: the verdict is `better` or `worse` with no margin, from the runs with a score, before the rule for lost runs. This is the larger number: the margin and the rule for lost runs only take verdicts away ([ADR 0010](adr/0010-the-test-grid-of-the-comparison.md), [ADR 0018](adr/0018-the-changes-after-the-review-of-m2.md)) |
| C1, in the 14 cells of the known shape | `better` plus `worse` in not more than 8.0%, with the same count. The limit of 6.0% does not apply to these cells, and they have no second run: a rate above 8.0% in the 10,000 comparisons is a failure ([ADR 0019](adr/0019-the-cost-of-the-method-and-the-known-shape.md)) |
| C2 | An interval that does not hold the true difference in not more than 6.0%. A comparison with no interval (`not known`) does not count as a miss. |
| C3 | `not different` in not more than 3.2%, in the cells with a shift of 0.05 or 0.10 |
| C5 | In the cells with 100 tasks, 4/4 runs, a mean of 0.30 or 0.50, and a shift of 0.05 (4 cells): take the median of the number of tasks that agentab gives as necessary to show a change of the size of the margin. Simulate a shift of 0.05 with that number of tasks. The verdict is `better` in 70% to 90% of the comparisons. In the other 66 cells with 100 tasks and a shift of 0.05, the same procedure finds the change in 70% or more (`make prove` only, [ADR 0018](adr/0018-the-changes-after-the-review-of-m2.md)). agentab gives no number of runs, and a test of the command checks that ([ADR 0022](adr/0022-the-number-of-runs-goes-out-of-compare.md)). |
| C7 | With a control: `better` plus `worse` in not more than 6.0% |
| C10 | One version, 50 tasks or more, 2, 4, or 10 runs for each task, all values of the mean, the two types of task (90 cells). Count only the comparisons where the report gives the size. A cell with fewer than 1,000 such comparisons has no limit. In each other cell, a new pair of single runs has a difference larger than the reported size in not more than 7.0% of the comparisons, and a difference smaller than the reported size in not more than 97.0%. In the cells with 100 tasks or more and a mean of 0.30 or 0.50, the report gives the size in each comparison. ([ADR 0007](adr/0007-the-limit-of-claim-c10.md) gives the reason for this text.) |
| C11 | The cells and the data of C10. Count only the comparisons where the report gives the share "3 points or more". A cell with fewer than 1,000 such comparisons has no limit. The true share of a cell is the share of new pairs of single runs that differ by 3 points or more. The reported share is the mean of the shares in the reports. In each other cell, the reported share is not more than 3.0 points below the true share. In the cells with 100 tasks or more and a mean of 0.30 or 0.50, it is also not more than 3.0 points above the true share. ([ADR 0010](adr/0010-the-test-grid-of-the-comparison.md)) |

Rules for these tests:

- **Fixed seeds.** The seed of a cell comes from one constant and the index of the cell. A simulation test gives the same result each time. A change of the constant is written in the report of the change, with the reason.
- **A cell near the limit.** If a cell is above its limit, run that cell again with 100,000 comparisons. It passes only if the rate is then not more than 5.5% (C1, C2, C7) or 2.9% (C3). Do not change the seed to pass: the second run uses the seed of the first run, so its first 10,000 comparisons are the same. This rule does not apply to the cells of the known shape.
- **A limit is not changed to make a test pass.** If a cell fails, the method changes, or agentab says `not known` for that shape of data. A change of a limit or of the grid needs an ADR.
- **`not known` by a rule on the data.** agentab can say `not known` from a property that it can see in the data (for example: fewer than some number of tasks have a difference that is not 0). The rule is in an ADR and in the documents for users. The test output gives the share of `not known` for each cell.
- **Not too careful.** A method can keep C1 and be of no use, because it almost never gives a verdict. Three tests guard against this.
  - In the cells with 100 or more tasks, a mean of 0.30 or 0.50, equal numbers of runs, and no lost runs (80 cells), the share of `not known` by a rule on the data must be 0.
  - **The cost of the method.** In the 70 cells with a shift of 0.10 and 100 tasks, count the comparisons where the verdict is in the direction of the true difference. The mean of the 70 shares must be 70% or more (`make prove` only).
  - C5 is the third guard.
  - This rule had a floor: a rate of C1 of 4.0% or more in its 80 cells. The method does not meet it, and no method that was tried meets it together with C1. A decision replaced the floor with the test for the cost ([ADR 0019](adr/0019-the-cost-of-the-method-and-the-known-shape.md)). The output of `make prove` still gives the rates of the 80 cells.
- **The grid in this document is the grid in the code.** The test output lists each cell with its rates.

#### Result today

`make prove` runs the 2,280 cells of the comparison, the exact calculation of the known shape, and the 90 cells of the noise report. The highest rate of each claim, in 10,000 comparisons for each cell:

| Claim | Cells | Highest rate | Limit | Result |
|---|---|---|---|---|
| C1, main cells | 700 | 4.93% | 6.0% | holds |
| C1, the differences cancel without symmetry | 70 | 4.20% | 6.0% | holds |
| C1, lost runs | 240 | 4.79% | 6.0% | holds |
| C1, continuous score | 120 | 4.38% | 6.0% | holds |
| C1, the shapes of the review of M2 | 68 | 4.38% | 6.0% | holds |
| C1, the known shape above the limit | 14 | 7.61% | 8.0% | holds, with its own limit |
| C1, the known shape, the exact rate for each number of tasks from 10 to 110 | 101 numbers of tasks | 7.08% | 8.0% | holds, with its own limit |
| C2 | 1,050 | 5.19% | 6.0% | holds |
| C3 | 700 | 1.77% | 3.2% | holds |
| C5, the 4 cells of the claim | 4 | `better` in 82.46% to 86.25% | 70% to 90% | holds |
| C5, the lower limit in all cells with 100 tasks and a shift of 0.05 | 70 | found in 79.38% to 91.03% | 70% or more | holds |
| C7 | 18 | 4.18% | 6.0% | holds |
| Not too careful: no `not known` by a rule | 80 | 0 | 0 | holds |
| Not too careful: the cost of the method | 70 | found in 73.1% (the mean) | 70% or more | holds |

No cell needed the second run with 100,000 comparisons.

**Claim C1 holds with a limit of 8.0%, not 6.0%, in one known shape.** The second review of M2 found it. Each task goes from 1 to 0 with a probability `q`, and each other task goes from 0 to `q / (1 - q)`, with one run and no noise. The mean difference is 0. The test `TestKnownShapeExact` calculates the rate with no random numbers, for each number of tasks from 10 to 110 and for `q` from 0.250 to 0.499 in steps of 0.001 (all numbers of tasks in `make prove`, 20 tasks in `make check`). For 32 of the 101 numbers of tasks, the highest rate is above 6.0%: 15, 19, 20, 24, 25, 29, 30, 35 to 38, 42 to 44, 49 to 51, 56 to 59, 65, 66, 73 to 75, 83, 84, 87, 93, 94, and 103 tasks. Their rates are 6.00% to 7.08%, with `q` from 0.326 to 0.495. The highest are 7.08% for 20 tasks (`q` = 0.469) and 6.96% for 25 tasks (`q` = 0.476). For the other 69 numbers of tasks, the highest rate is 4.42% to 6.00%. All are below the limit of 8.0%. A smaller step of `q` can find more: the review of M3 found 52 tasks with a step of 0.0005. With noise of a standard deviation of 0.05 on the scores, the rate is below 6.0%. With scores of 0 and 1, it was below 6.0% in measurements with 10 to 100 runs for each task. With 200 runs or more, a pass rate is a score with little noise, and the review of M3 measured rates above 6.0% again, up to 6.7%. Two cells of the grid test this now, with 200 runs for each task: 6.17% for 15 tasks and 5.73% for 24 tasks. The measurements with 500 runs or more are not a test of the repository: ADR 0019 has the numbers and their source. The cause: the exact test is valid when the differences are symmetric around 0, and here they are not, and the interval alone is too narrow when the sum has few possible values. The method did not change for it. The shape is a set of 14 cells with a limit of 8.0%, by a decision ([ADR 0019](adr/0019-the-cost-of-the-method-and-the-known-shape.md)). In the 10,000 comparisons of each cell, the rates are 5.73% to 7.61%. The highest is the cell with 20 tasks and `q` = 0.470, where the exact rate is 7.07%. The cell with 25 tasks and `q` = 0.476 gives 6.68%, and its exact rate is 6.96%.

**agentab is more careful than the planned rate.** In the 80 cells of the rule "not too careful", the rate of C1 is 0.00% to 4.81%. It is below 4.0% in 38 of the 40 cells with 100 tasks and in 18 of the 40 cells with 400 tasks. The first plan had a floor of 4.0% for these cells. Before the review of M2, the first method was below it in 12 cells with 100 tasks. That method gave wrong verdicts in the shapes of the review, in up to 14% of the comparisons. The method that corrects this adds more to the interval for what a sample cannot show, and an exact test for few tasks. With no difference, `better` or `worse` comes in 1.9% of the comparisons with 100 tasks and in 3.4% with 400 tasks (the mean of the main cells). No method that was tried keeps the limit of C1 and the floor together ([ADR 0011](adr/0011-the-interval-method.md) has the tables). The decision: the method stays, the floor is removed, and the test for the cost of the method takes its place. With a true difference of 10 points and 100 tasks, the verdict is in the correct direction in 73.1% of the comparisons (the mean of 70 cells, limit 70% or more).

In the cells with lost runs, the rule for lost runs changes almost all verdicts to `not known`: the final verdict is `better` or `worse` in 0.01% of the comparisons on average. This is the cost of the rule ([ADR 0013](adr/0013-lost-runs-in-a-comparison.md)).

### 3. Real data

Simulated noise is simpler than real noise. Thus the same claims are tested on public results from real agents ([`validation/`](../validation/README.md)). `make validate` runs all checks of this layer and compares each output with its recorded output.

- **A version against itself.** Divide the runs of one version into two parts and compare them. This is case 1 of the invariant.
- **A real pair with exchanged versions.** Take two different versions. On each task, exchange the two with probability 1/2. The mean difference is then 0 by construction, but the versions differ on single tasks. This is case 2 of the invariant, with the real differences between real versions.
- For these two checks: use each version and each pair of a data set (a minimum of four), and 5,000 comparisons for each. agentab gets all tasks and all runs, and a lost run as a lost run. Over all comparisons of one type together, `better` plus `worse` occurs in not more than 6.0%. The count is the verdict before the rule for lost runs, which is the larger count. A limit for one pair alone is not set, because one fixed set of tasks is not a sample of new tasks.
- **The second implementation.** Two Python scripts with no code of agentab. The first (`validation/tau2/check.py`) was written before the Go code. It calculates the difference and its standard error for pairs of versions (the lines `Exact values` in its output). The Go code must give the same difference and the same standard error to 5 decimal places, on the same set of tasks. If the two use a different multiplier for the interval, the documents state that difference. The second (`validation/checks/second.py`) has the full method: the interval, the exact test, the verdict rule, and the rule for lost runs. For each pair of a data set, with no margin and with a margin of 5 points, the Go code must give the same difference, standard error, interval, and cases of the lost runs to 0.000002, and the same tasks, verdict, and cause. For each version, it must give the same numbers of the noise report.
- **The noise report against the reference.** For each version of the public data, the share of tasks where two runs differ and the size for 95% agree with `check_output.txt` (column `AA-diff`) and `one_run_trap_output.txt`, to 1 point. `sh validation/tau2/noise_check.sh` runs this check. The limit is applied to the recorded numbers as they are (most of them are rounded to a whole percentage). Result today: 14 of 17 versions are inside the limit for all numbers. For 3 versions, one number of `one_run_trap.py` is outside it, by 1.1 to 1.8 points. That script uses 4,000 random draws. The same method with 100,000 draws agrees with agentab, and so does an exact second calculation ([`validation/README.md`](../validation/README.md)).
- **Result today for the first reference** (`sh validation/tau2/compare_check.sh`, recorded in `validation/tau2/compare_check_output.txt`): the difference and the standard error are the same to 5 decimal places for the 5 pairs of the reference. A version against itself: `better` or `worse` in 1.3% of 20,000 comparisons (4 versions). A real pair with exchanged versions: 1.8% of 20,000 comparisons (4 pairs). The reference uses the multiplier 1.96 for its interval, and agentab uses the interval of [ADR 0011](adr/0011-the-interval-method.md), which is wider. So the intervals are not the same, and only the difference and the standard error are compared.
- **The shapes of the real data as cells of the simulation.** The test `TestRealData` uses the scores of each real pair as the tasks of a cell, with 10,000 comparisons for each cell and the rule for a cell near the limit. It runs only in `make validate`.
  - C1, with the versions exchanged: draw 20, 50, 100, or 400 tasks with their real runs, and exchange the two versions on each task with probability 1/2. Limit 6.0%.
  - C1, with the differences moved: each task has one run for each version, and its difference `d` becomes `(d - mean) / (1 + |mean|)`. The mean difference is then 0, the differences are not symmetric around 0, and the scores are not 0 or 1. Limit 6.0%.
  - C2: draw 50, 100, or 400 tasks from a real pair. The true difference is the mean difference of the pair. The interval does not hold it in not more than 6.0%.
  - C5: for each pair with a difference of 5 points or more, agentab gives the number of tasks for a change of that size. With that number of tasks, the change is found in 70% or more of the comparisons. Above 90% is information.
  - The draws come from one fixed set of tasks. They show what more tasks of the same kind give. They are not new tasks.
- **Data that the design did not see.** The method was developed with one data set. The same checks run on two more public data sets, with this rule: the conversion, the pairs, the checks, and the limits are written and committed before a script reads a score. The checks then run one time, and the first output is the recorded output. A check that fails is a result, and it does not change a limit. A defect of a script can be corrected, and the documents then say so ([ADR 0020](adr/0020-the-proof-on-real-data.md)).
- **Result today** (`make validate`, recorded in `noise_output.txt`, `pairs_output.txt`, `invariant_output.txt`, and `cells_output.txt` of each data set):

  | Check | Limit | First data set: 17 versions, 65 pairs, 97 tasks, 4 runs | Second: 12 versions, 66 pairs, 500 tasks, 10 runs | Third: 7 versions, 21 pairs, 89 tasks, 5 runs |
  |---|---|---|---|---|
  | The noise report against `second.py` | all the same | 17 of 17 versions | 12 of 12 | 7 of 7 |
  | The comparison against `second.py` | all the same | 65 of 65 pairs | 66 of 66 | 21 of 21 |
  | A version against itself | 6.0% | 1.79% of 85,000 | 2.94% of 60,000 | 1.29% of 35,000 |
  | A real pair with exchanged versions | 6.0% | 2.36% of 325,000 | 3.90% of 330,000 | 2.48% of 105,000 |
  | C1, the versions exchanged, highest cell | 6.0% | 5.10% | 5.07% | 5.01% |
  | C1, the differences moved, highest cell | 6.0% | 5.13% | 4.33% | 4.35% |
  | C2, highest cell | 6.0% | 4.86% | 5.30% | 4.79% |
  | C5, the change is found in | 70% or more | 81.87% to 87.18% | 80.67% to 86.51% | 82.94% to 86.80% |

  The design did not see the second and the third data set. No cell needed the second run with 100,000 comparisons. One script stopped in its first run on the second data set because of a defect of the script, and it was corrected ([`validation/README.md`](../validation/README.md)). All three data sets have scores of 0 and 1.

The data are downloaded, not stored in the repository. These tests do not run in each CI run.

**Is agentab of use on real data.** This is not a claim with a limit. The recorded outputs give the numbers: of the real pairs with a measured difference of 10 points or more, agentab says `better` or `worse` for 20 of 21 (first data set), 42 of 42 (second), and 12 of 13 (third). Of the pairs with 5 to 10 points: 5 of 18, 6 of 6, and 0 of 4. Below 5 points: 0 of 26, 10 of 18, and 0 of 4. `not different` with a margin of 5 points occurs only in the second data set (10 pairs), which has 500 tasks and 10 runs.

### 4. Golden files

The text output, the JSON output, and the exit code for a fixed set of inputs are stored as files. A change of the output shows in the diff of the pull request, and a person must approve it.

An error of the program gives exit code 3, and not 2, which is the code of `not known`. `TestAnErrorOfTheProgramGivesExitCode3` gives each command an output that has a fault in each write ([ADR 0023](adr/0023-an-error-of-the-program.md)). The message for such an error asks the user to post it, so two tests check its text: it has no control character (`TestAnErrorOfTheProgramIsPrintable`), and it gives each file without the folders of the machine (`TestAnErrorOfTheProgramShowsNoFolder`, `TestPlace`).

### 5. Tests that must be able to fail

A test that cannot fail is not evidence. For each change of the statistics, the reviewer breaks a copy of the code on purpose and checks that a test fails. The measured numbers of this table are recorded in [`validation/checks/changes_output.txt`](../validation/checks/changes_output.txt), with the code of each change.

| Change | The test that must fail |
|---|---|
| Count each pair of runs as an independent unit (ignore the task as the unit) | C1 in the `swapped` cells, and the real pair with exchanged versions. The `same` cells do not find this error. Measured: C1 is 10.3% to 14.1% in the 5 `swapped` cells with `mixed` tasks, 4/4 runs, and a mean of 0.50, which are in the small set of `make check`, and 19.6% in one cell of the review of M2. C5 fails in its 4 cells (`better` in 93.8% to 97.8%). On real data (the checks of `make validate` on the first and the third data set, with 1,000 comparisons for each line): 12.6% and 17.9% for the real pairs with exchanged versions (limit 6.0%), and each pair is different from `second.py`. A version against itself gives 3.2% and 2.8%, which does not find the error. |
| Make the interval narrower (a smaller multiplier) | C2. C3 finds it in few cells only. Measured with the multiplier 1.645: in the small set of `make check`, C2 fails in 2 cells (6.4% and 7.1% in 100,000 comparisons), and the unit tests with values by hand fail. In the full grid, C2 fails in 62 of the first 1,018 cells (the run was stopped there), in 26 of the 70 cells with 100 tasks and a shift of the margin, and in 66 of the 70 cells with 400 tasks and a shift of the margin (5.8% to 10.0% in 100,000 comparisons). C3 fails in 1 of these 70 cells with 400 tasks (3.3%, with a limit of 2.9% for the second run). With 100 tasks C3 cannot find it, because the interval is too wide for `not different`. C1 in the grid and the two checks of the invariant on real data do not find this change: C1 fails in none of its 700 main cells, and the exact test keeps the rate of `better` plus `worse` below the limit on the first and the third data set (3.3% to 4.3%, limit 6.0%). The other checks of `make validate` find it. The interval of each pair is different from `second.py`. `TestRealData` fails on the first and the third data set: C1 with the differences moved in 65 and 21 cells (up to 9.1%), and C2 in 106 and 38 cells (up to 9.5%). |
| Compare the versions without pairing by task | C5 (the necessary number of tasks is wrong), C1 in the `full` cells, and the second implementation. Measured, with the tasks of the candidate moved by one position: C5 fails in 2 of its 4 cells (`better` in 93.0% and 96.2%, limit 70% to 90%), C1 fails in 13 `full` cells of the small set (6.4% to 13.2%), and the cell of the known shape with 20 tasks fails (13.4%, limit 8.0%). The rates of the invariant on real data do not find it (0.0% to 0.5% on the first and the third data set). Of the checks of `make validate`, the second implementation finds it for each pair (`second.py`), and `TestRealData` fails on the first and the third data set: C1 with the differences moved in 54 and 18 cells with 400 tasks (up to 9.7%). |
| Remove the exact test (the interval decides alone) | C1 in the `full` cells. Measured: 9 `full` cells of the small set fail (6.4% to 7.6% in 100,000 comparisons), 6 with scores of 0 and 1 and 3 with scores that are not 0 or 1, and the unit tests of the exact test fail. The checks of `make validate` do not find it. With the change, on the first and the third data set, the rates of the invariant are 1.3% to 2.4%, no pair is different from `second.py`, and `TestRealData` passes. The cause: in the three data sets, the exact test changes none of the 26,892 intervals that do not hold 0 in the checks of the invariant, and the real shapes with 20 tasks have rates of 0.0% to 2.2%, far below the limit. |
| Give the size of the noise also when fewer than 3 tasks have different scores (set `minMixedTasks` to 0) | C10: 9 of the 90 cells fail, all with 2 runs for each task (measured with `make prove`) |
| Read a score of the runner wrong (for example `I` as 1), or drop the runs that are not in the log | C8 |
| Count a difference of exactly 3 points as less than 3 points | The unit test with 100 tasks (`TestNewNoiseADifferenceOfExactly3Points`) |
| Accept a log with a format version that the reader does not know | The test with a changed copy of a real log (`TestInspectReaderRefusesAChangedLog`) |

If one of these changes passes all tests, the tests are not sufficient, and the change is not merged.

### 6. Independent review

A reviewer who did not write the change reads it with one task: find an input for which agentab gives a confident wrong verdict. Each such input becomes a permanent test.

### 7. Reports from users

After the release, a report of a wrong verdict is the most valuable type of issue. Each one becomes a permanent test with the data of the report, if the user permits it.

### 8. The README

The README is the first text that a user reads, so it is tested as an output (claim C12). The README is short, and three pages have its details: [`guide.md`](guide.md), [`limits.md`](limits.md), and [`evidence.md`](evidence.md). The test reads the four pages in the same way, and "a page" below is one of them. The check has two steps, and each step fails when its two sides do not agree:

1. **A recorded output for each source.** `validation/tau2/readme.sh` runs the three commands that the README and the guide show, with the binary and the public results of the first data set, and compares what they print with `validation/tau2/readme_output.txt`. `make prove` compares the summary lines of the simulation with `validation/simulation/summary_output.txt`. The other recorded outputs of `validation/` are compared by `make validate`.
2. **The pages against the recorded outputs.** `readme_test.go` runs in `make check`. Each block of a page that shows a command of agentab must be the recorded output of that command, line for line (a line `  ...` stands for lines that are left out). Each recorded command must be shown in a page, and the first one in the README. Each number in the text of a page must be in a table of the test, with the recorded output or the line of code that it comes from. A number that is not in the table fails the test, and so does a text of the table that no page has. Each example of a plain file must be a file that agentab reads. Each badge at the start of the README must name the module of `go.mod`, a workflow that exists, or a file that exists (an outside service draws a badge, so the test cannot see what it shows). Each command of a page that names files of `examples/` must name files that exist. The quick start of the README starts with such a command: `examples/quickstart/test.sh` runs it in `make check` and compares the report with a recorded report, and it checks that the eval of the example makes the result files of the repository ([ADR 0028](adr/0028-the-way-to-the-first-verdict.md)).

What this check does not do: it does not read a sentence. It finds a number that changed, or an output that changed. It does not find a sentence that says something wrong about a correct number. A person must read the text.

## What these tests cannot show

- That the tasks of a user are like the real use of their agent.
- That the scores of a user are true.
- That a run is lost for a cause that does not depend on its result. The simulation loses runs at random.
- That the verdict is useful for the decision of the user. Only real use can show this.
- That real scores between 0 and 1 are like the simulated ones. The three public data sets have scores of 0 and 1.

## How to run the tests

| Command | What it runs | When |
|---|---|---|
| `make check` | Lint, unit tests, a small fixed part of the simulation (52 of the 2,280 cells of the comparison, the 4 cells of C5, the exact rate of the known shape for 20 tasks, and 10 of the 90 cells of C10), golden files, build. About 55 seconds. The test for the cost of the method does not run here. | Before each commit, and in CI |
| `make prove` | All cells with 10,000 comparisons for each cell. It prints the rates of each cell and the share of `not known`, and it compares the summary lines with the recorded output `validation/simulation/summary_output.txt`. About 5 minutes. | When the statistics change, and before each release |
| `sh validation/tau2/reproduce.sh` | The second implementation on the public data (about 3 minutes) | When the statistics change |
| `sh validation/tau2/noise_check.sh` | The noise report of agentab against the reference numbers on the public data (about 20 seconds, it needs Go) | When the noise report or the input changes |
| `sh validation/tau2/compare_check.sh` | `agentab compare` on the public data: the second implementation, and the invariant on real results, where the script starts the command 40,000 times (about 2 minutes, it needs Go) | When the statistics, the comparison, or the input changes |
| `sh validation/tau2/readme.sh` | The three commands that the README and the guide show, on the public data, against their recorded output (about 10 seconds after the first download, it needs Go) | When the text output changes |
| `make validate` | All checks on real data: the four scripts above, and for each of the three public data sets all versions and all pairs (the second implementation, the invariant through the command, and `TestRealData`). It compares each output with its recorded output. About 45 minutes, it needs Go, and the first run needs the network | When the statistics, the comparison, or the input changes, and before each release |
| `sh scripts/release_test.sh` | The test of the release script: the calls that are wrong, the archives of a test version, the checksums, the content and the system of each binary, and the version text (about 30 seconds the first time) | When the release script changes, and in the release workflow |
| `python3 -I -B check.py` in `cmd/agentab/testdata/noise/` and in `cmd/agentab/testdata/compare/` | A second calculation of the numbers in the golden files | After each update of a golden file |
| `sh internal/input/testdata/inspect/make.sh` | Makes the test files of the reader again with the real runner in Docker | Only on purpose, for a new version of the runner |

### Before a release

A person runs `make check`, `make prove`, and `make validate` on a clean copy of the commit that gets the tag. CI does not run the last two: they take about 5 and 45 minutes, and `make validate` downloads data from three public sources. [`docs/releasing.md`](releasing.md) has all steps of a release.
