# ADR 0022: The number of runs goes out of `compare`

Status: accepted (2026-12-29) for the removal. The owner of the project decided it at the gate of the milestone that made the proof on real data. The words of the text output and the values of `next.action` in this record are proposals until the owner accepts them.

This record replaces item 4 of [ADR 0015](0015-what-is-missing.md), and it changes the table of item 5 of that record and the field `next` of [ADR 0017](0017-the-interface-of-the-compare-command.md).

## Context

When the verdict was `not known` and a margin was set, `compare` gave two numbers for the margin: the number of tasks that is necessary, and the number to multiply the runs for each task by ("these 100 tasks with about 2.5 times the runs for each task", and the field `next.runs_factor` of the JSON output). Item 4 of ADR 0015 has the calculation.

The number of runs was wrong in two reviews, one after the other:

- The first review of the proof on real data found a shape of data where the number was too small in 18.16% of the comparisons. With that first form, 24 of the 132 shapes of the last test of the number were above its limit.
- The calculation changed. The second review, of the corrections, found two more kinds of data where the number was wrong: tasks with one run together with tasks with more runs, and data where few tasks have noise.
- The calculation changed two times more. No reviewer saw the last two changes. None of the three changes had a decision of the owner.
- After the three changes, the number was still wrong where no number of runs is sufficient for the tasks. It was only rare there: 248 numbers in 180,000 comparisons, and a comparison with such a number of runs found the difference in 43% of the cases, not in 80%.

The cause is not a fault of one formula. The number needs the variation of the true difference between the tasks, apart from the noise between the runs. With much noise, that variation is the difference of two numbers that are almost equal, and the data of one comparison do not show it well.

Two facts made the decision easy. The verdict does not depend on this number. And the tool has no release, so no user has the old output.

## Decision

1. **`compare` gives no number of runs.** The text output has no "these N tasks with about F times the runs for each task". The JSON output has no field `runs_factor`: the field is removed, and it is not `null`.
2. **What the text says about more runs, when it gives the number of tasks.** One sentence comes after the number of tasks, and it is the same for each comparison:

   ```
   To show a change of 3.0 points (the margin): about 624 tasks with the runs of these files.
   More runs for each task make only the noise smaller. agentab gives no number of runs.
   ```

   The sentence does not say that more runs are sufficient, and it does not say that they are not. It says what more runs do, and that agentab gives no number for them. The sentence of the last form of ADR 0015 ("It is not sure that more runs for each task make these tasks sufficient: use more tasks") goes out with the calculation that selected it.
3. **The other sentences of "what is missing" do not change.** When the tasks of the files are sufficient for the margin, the text still says "More tasks or more runs make the interval narrower". When no task has a difference, it still says "Use more tasks, or more runs for each task". These sentences have no number.
4. **`next.action` has four values.** The value `add_tasks_or_runs` is removed, and its cases get `add_tasks`.

   | Value | When |
   |---|---|
   | `give_different_runs` | The two versions have the same runs |
   | `repeat_lost_runs` | The verdict is `not known` because of the lost runs |
   | `set_margin` | The interval holds 0, or the exact test does not confirm it, and no margin is set |
   | `add_tasks` | All other cases |

5. **The field `next` of the JSON output** has `action`, `smallest_change`, `change` (the size that `tasks` refers to: the margin), and `tasks` (the number of tasks in total). Each number is `null` when agentab cannot give it.
6. **The code that only this number used is removed:** the function `RunsFor`, the noise part of the variance of a task difference and the two fields that said if it is known, the sum of the fourth powers of the task differences, the fields `RunsFactor` and `RunsCanHelp`, their unit tests, the simulation test `TestRunsNecessary` with its 132 shapes, and the second calculation of the number in `cmd/agentab/testdata/compare/check.py`.

### What does not change

- "The smallest change that these data can show" and the number of tasks (items 1 to 3 of ADR 0015), with claim C5 as their test.
- The line `noise` of the text output and the field `two_runs_of_a_task` of the JSON output. They come from the runs of each version, and not from the removed code.
- The noise report of `agentab noise` keeps its line "with two times the runs" ([ADR 0006](0006-the-numbers-of-the-noise-report.md), [ADR 0021](0021-the-changes-after-the-code-review-of-m3.md)). It is a different number: the best case of one version for a stated number of runs. It does not say how many runs are necessary.
- The scope. [ADR 0001](0001-scope-ends-at-the-verdict.md) keeps "how many more tasks or runs are necessary" in scope. agentab gives the number of tasks. A number of runs can come back with a new decision record, a method, and a test.

## Alternatives that were not selected

- **Keep the number, and review it again.** This was the recommendation of the gate summary of that milestone. Each of two reviews found a new kind of data with a wrong number, so a third review was likely to find one more.
- **A largest value for the number** (for example no number above 10 times the runs). It removes a part of the wrong numbers. It is a new rule with a value that needs a measurement, for a number that is still an estimate from one comparison.
- **Keep the field `runs_factor` with the value `null`.** A field that is always `null` is of no use to a program, and no program reads it today.

## Evidence

- `TestCompareGivesNoNumberOfRuns` in `cmd/agentab`: for each golden case, the text output has no number of runs, and the field `next` of the JSON output has exactly the four fields of item 5 and one of the four values of item 4. The test fails on the code before the removal. The golden case `more-runs` has data for which the removed calculation gave "about 2.5 times the runs".
- The golden files of the cases with a number of tasks changed on purpose: the sentence of item 2, and no field `runs_factor`.
- `check.py` calculates the other numbers of `next` again, as before.

## Consequences

- Where more runs with the same tasks are sufficient, agentab does not say so. The user gets the number of tasks.
- A program that acts on `next.action` has one case less. It cannot read from the output that more runs are an option.
- Claim C5 of `docs/testing.md` is about the number of tasks only.
- `make check` is shorter, because the 10 shapes of `TestRunsNecessary` do not run.
- Item 4 of ADR 0015, its evidence, and its three changes after the reviews stay in that record as history. The three changes were proposals, and they have no object now.
