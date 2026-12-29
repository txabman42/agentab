# ADR 0012: The verdict rule and the margin

Status: accepted (2026-12-29)

## Context

`docs/design.md` gives the order of the verdict rules and leaves these questions open:

- Rule 1 (`not known` because the data cannot support a verdict) had no numbers. The owner accepted on 2026-12-28: a minimum number of tasks, and `not known` when no task has a difference. Other tools give a confident result for 10 tasks that all pass, or an interval from 0 to 0.
- Open question 2: the default margin.
- Open question 5: the order of the margin rule and the direction rules (the margin first, or the direction first).
- Open question 6: the unit of the margin.

The interval is the interval of [ADR 0011](0011-the-interval-method.md). `low` and `high` are its ends, and `n` is the number of tasks that the two versions share.

## Decision

Use the first rule that applies:

| Order | Condition | Verdict |
|---|---|---|
| 1a | The two versions have the same file or the same runs ([ADR 0014](0014-the-checks-between-the-sides.md)). With a control, this is also so when the candidate has the file or the runs of the baseline | `not known` |
| 1b | `n` is less than 10 | `not known` |
| 1c | No task has a difference: the mean score of each task is the same in the two versions, apart from a rounding error ([ADR 0021](0021-the-changes-after-the-code-review-of-m3.md)) | `not known` |
| 2 | A margin is set, and `low - 1.92 / n` is above `-margin`, and `high + 1.92 / n` is below `+margin` | `not different` |
| 3 | The interval does not hold 0, and the exact test of ADR 0011 gives a probability above 0.05 | `not known` |
| 4 | `low` is above 0 | `better` |
| 5 | `high` is below 0 | `worse` |
| 6 | All other cases | `not known` |

After these rules, the rule for lost runs of [ADR 0013](0013-lost-runs-in-a-comparison.md) can change a verdict to `not known`.

The output always has the difference and the interval, also for `not known`. For `not known`, the output gives the cause.

### The numbers of rule 1

- **10 tasks.** This is the smallest number of tasks in the test grid. The claims have no test for fewer tasks, so agentab gives no verdict for fewer. The number is not selected from a result: with 10 tasks, the method keeps C1 and C2 in all cells of the grid.
- **No task has a difference.** This is the accepted change as the owner wrote it. Such data do not show how large a difference can be: all information is in the number of tasks. The interval is not 0 to 0 in this case (for 12 tasks it is -24.2 to +24.2 points), and with many tasks it would be inside a margin. A verdict of `not different` would then be possible from the interval alone. The rule does not give it, because the accepted change says `not known`. If the owner wants `not different` for many tasks with no difference, rule 1c is the line to remove. The simulation tests do not depend on it.

### The rule for `not different` (rule 2)

An interval of 95% can miss the true difference on one side more frequently than on the other. Claim C3 has a limit for one side: `not different` in not more than 3.2% of the comparisons when the true difference is as large as the margin. With the interval alone, 12 of 700 cells were above that limit, up to 4.0% (the table of ADR 0011, from the scratch program). All had 400 tasks.

Thus each end of the interval moves out by `z^2 / (2n)`, which is `1.92 / n`, before it is compared with the margin. The Wilson interval for a share has its centre moved by the same amount for the same reason. With this rule, no cell of C3 is above 3.2% in `make prove`, and the highest rate is 1.77%. The 12 cells were measured with the first method of ADR 0011. The rule was not measured again without the move for the method of today.

The comparisons are strict: an interval that ends exactly at the margin is not inside it.

The cost: with a margin of 5 points, `not different` needs about 115 tasks or more (`3.84 / (n + 3.84) + 1.92 / n` must be below 0.05). In the cells with 400 tasks and a true difference of 2.5 points, agentab gives `not different` in 34% of the comparisons (the mean of 70 cells in `make prove`).

### The order of the rules (open question 5)

The margin comes first, as the design proposed. A small difference that is sure, but smaller than the margin, gives `not different`. The user set the margin as "the smallest difference that is important to me", so this is the answer to the question of the user. The output shows the difference and the interval, so the user sees that the difference is not 0.

### The margin (open questions 2 and 6)

- **No default.** With no margin, rule 2 does not apply, and `not different` is not possible. A default would be a number that agentab selects for the user, and the verdict would depend on it without a decision of the user.
- **The unit is the point:** one hundredth of the range of the score. `--margin 3` is 3 points, a difference of 0.03 between two mean scores. This is the same for scores of 0 and 1 and for scores between 0 and 1, because each score is from 0 to 1 (ADR 0004). The margin is a number from 0.1 to 100, written with digits and not more than one decimal place. A margin below 0.1 points is below what a comparison can show, and a form such as `1e-300` or `0x1p3` is a mistake in almost all cases. agentab stops with an error for them.
- The text output writes each difference in points. The JSON output writes each number in the unit of the score (0.03), the margin included, as the noise report does (ADR 0009).

## Consequences

- A user who gives `--margin 0.05` gets an error that says how to write a margin of 3 points. A user who gives `--margin 0.5` for 50 points gets a margin of 0.5 points: `not different` is then almost never possible. The verdicts `better` and `worse` do not change with the margin, except that rule 2 comes first. The output states the margin in points.
- A comparison of fewer than 10 tasks is always `not known`. The output says "use 10 tasks or more".
- Two versions that give the same score on each task are `not known`, for each number of tasks.
- Rule 2 can give `not different` when the interval does not hold 0. In the simulation tests with a margin of 0.05, this makes the verdicts `better` and `worse` rare when the data are many (400 tasks with 10 runs). Claim C1 is thus counted on the verdict with no margin, which is the larger number (ADR 0010 and [ADR 0018](0018-the-changes-after-the-review-of-m2.md)).
