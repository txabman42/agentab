# Design

Status: the `noise` command, the `compare` command, and the input exist. The decisions for `noise` and the input are in [ADR 0002 to 0009](adr/). The owner accepted them on 2026-12-28. The decisions for `compare` are in [ADR 0010 to 0019](adr/). They were accepted at the gate of the milestone on 2026-12-29, without [ADR 0016](adr/0016-many-candidates.md) (many candidates), which stays a proposal and is not built for the first release. [ADR 0022](adr/0022-the-number-of-runs-goes-out-of-compare.md) removes the number of runs from the output of `compare`. [ADR 0020](adr/0020-the-proof-on-real-data.md) (the proof on real data) was accepted at the gate of its milestone on 2026-12-29. The scope is decided ([ADR 0001](adr/0001-scope-ends-at-the-verdict.md)). Each open point is in [Open questions](#open-questions).

The words in this document are defined in [`CONTEXT.md`](../CONTEXT.md).

## The root problem

An agent gives different results when it does the same task again. Public data show the size of this noise: two runs of the same version give a different result on 10% to 24% of the tasks. Two single runs of the same version differ by 3 points or more in about half of the comparisons ([evidence](../validation/README.md)).

A team that changes an agent wants one answer: is the candidate better or worse than the baseline, and by how much? A common way to decide is to compare two numbers and to take the difference as real. With this noise, that answer is frequently wrong.

A sound answer needs three things at the same time:

1. **A fair comparison.** The same tasks, the same environment, the same way to score.
2. **A true score for each run.** A check that a machine can do, or a label from a person.
3. **Sufficient data.** Sufficient tasks and runs for the size of the change.

agentab does not make these three things. [The guide](guide.md#get-the-result-files) says how a team gets them from a runner or from a small eval loop, and [`examples/quickstart/`](../examples/quickstart/) has such a loop. agentab does the step that comes after them:

- It checks the fair comparison as far as the data show it, and it states what it could not check.
- It takes the scores as given.
- It tells you if the data are sufficient. If they are not, it tells you how much is missing.

## What agentab does

agentab has two commands:

- **`noise`** reads the repeated runs of one version. It reports how much the results of that version change when nothing changed, and how small a change a comparison on these tasks could show. It needs no candidate, so it is the first thing that a user can run. It is a small command. Other tools also report the noise between runs. The noise report is the first step to a comparison, not the part of agentab that is new.
- **`compare`** reads the results of a baseline and of a candidate on the same tasks. It gives a verdict (`better`, `worse`, `not different`, `not known`), the difference with its interval, the noise, and the comparison quality.

The scope ends at the verdict. [ADR 0001](adr/0001-scope-ends-at-the-verdict.md) lists what is out of scope.

## Input

The first input format is a plain file, one file for each version, one line for each run (JSON Lines):

```json
{"task": "refund-017", "score": 1}
{"task": "refund-017", "score": 0}
{"task": "refund-018", "score": 1}
{"task": "refund-019", "lost": true}
```

| Field | Necessary | Meaning |
|---|---|---|
| `task` | yes | The identifier of the task. The two files must use the same identifiers. |
| `score` | yes, unless `lost` | A number from 0 to 1. Higher is better. Use 1 and 0 for pass and fail. A score outside this range is an error. |
| `lost` | no | `true` when the run has no score because of a fault outside the agent. |
| `run` | no | The number of the run of this task in this file (0 or a larger whole number). With it, agentab finds a run that is in the file two times and a run that is not in the file. |
| `agent` | no | A stable name of the agent. See [Identity](#identity-of-the-agent-and-of-the-version). |
| `version` | no | The version of the agent that made the run. |

Repeated runs have two forms, and they can be mixed:

- More than one line with the same `task` in one file.
- More than one file for the same version. Each file is then one more run of each task. Most runners write one file for each execution, so an eval that runs three times gives three files.

```
agentab noise run1.jsonl run2.jsonl run3.jsonl
agentab compare --baseline base1.jsonl base2.jsonl --candidate cand1.jsonl cand2.jsonl
```

A reader converts the result file of one runner to this model. The first reader comes with the first command, so that a person can use agentab on files that they already have. The first reader reads the JSON log of [Inspect AI](https://inspect.aisi.org.uk/). The default log of Inspect AI is a `.eval` file, which the first reader cannot read. Write the log as JSON (`inspect eval --log-format json`), or convert a log that you have (`inspect log convert --to json --output-dir DIR FILE`). agentab finds the format of each file from its content, so plain files and logs can be given together.

The exact rules are in the decision records: the plain format in [ADR 0004](adr/0004-the-plain-format.md), lost runs in [ADR 0002](adr/0002-a-lost-run-is-not-a-score.md), several files in [ADR 0005](adr/0005-several-files-for-one-version.md), and the reader in [ADR 0008](adr/0008-the-reader-for-inspect-ai.md).

### Identity of the agent and of the version

The fields `agent` and `version` are optional. agentab uses them only to find mistakes in the input. It does not use them for the statistics.

| Check | Result |
|---|---|
| The files of one side have more than one `version` | Error |
| The files of one side have more than one `agent` | Error |
| The logs of a runner for one side have more than one eval name, more than one model, or more than one scorer | Error |
| Two logs of a runner for one side have the same run (the same identifier of the runner) | Error |
| The baseline and the candidate have the same `version` | Warning: this is a comparison of a version with itself |
| The baseline and the candidate have a different `agent` | Warning: this is a comparison of two agents, not of two versions of one agent |
| The control and the baseline have a different `version`, a different `agent`, or a different model | Error |
| Two sides are logs of different evals, or have logs with a different scorer | Error |
| The candidate has the same file, or the same run of a runner, as the version that it is compared with | The verdict is `not known` |

- `agent` is the answer to "which agent is this". It stays the same when the version changes. Any stable name is accepted. A team that has workload identities can use them here, for example a SPIFFE ID such as `spiffe://example.org/ns/support/sa/refund-agent`.
- `version` is the answer to "which configuration of the agent made this run": the model, the prompts, the tools, and the code. A workload identity does not give this, because it usually stays the same across deployments.
- In OpenTelemetry terms these are `gen_ai.agent.id` and `gen_ai.agent.version`.
- [ADR 0014](adr/0014-the-checks-between-the-sides.md) has all checks between the baseline, the candidate, and the control, and the line between an error and `not known`.
- agentab does not verify an identity. It does not talk to an identity system. A check that a result file really comes from the stated agent (for example a signature made with a workload identity) is a possible later step. It is not planned.

## Method

The method is simple by intent. Each step can be explained in one sentence.

1. **Pair by task.** Use the tasks that have a minimum of one run with a score in the two files. Count and report the other tasks.
2. **One number for each task and version.** Take the mean score of the runs of the task. Repeated runs make this number more exact. They do not add tasks.
3. **One difference for each task.** Candidate minus baseline.
4. **The difference** is the mean of these values.
5. **The interval** is the 95% interval of that mean, with the tasks as the units. Its formula adds tasks that are not real to the data, one half with a difference of +1 and one half with -1, so that few tasks with a difference do not give a narrow interval ([ADR 0011](adr/0011-the-interval-method.md)). It never has zero width, and its centre is nearer to 0 than the difference.
6. **The noise** comes from the repeated runs: how much the score of the same version changes on the same task.
7. **The verdict** comes from the interval and the margin (see below). An interval that does not hold 0 must also pass an exact test that exchanges the two versions on each task. This test keeps the planned rate when few tasks carry the difference.
8. **What is missing.** From the measured variation and the interval formula, calculate how small a change these data can show, and how many tasks are necessary to show a change of the size of the margin. With no margin, agentab gives no number of tasks ([ADR 0015](adr/0015-what-is-missing.md)). agentab gives no number of runs: more runs make only the noise smaller, and the data of one comparison do not show well if more runs are sufficient ([ADR 0022](adr/0022-the-number-of-runs-goes-out-of-compare.md)).

### The noise report

The `noise` command uses the repeated runs of one version. It needs two runs or more for each task. It reports:

- The share of the tasks where two runs give a different score (for scores of 1 and 0), and the share of the tasks that pass in some runs and fail in others.
- How large the difference between two single runs of this version is, with no change at all: how frequently it is 3 points or more, and the size that 95% of the differences are not larger than.
- The smallest change that a comparison on these tasks could show, for the number of runs in the files and for two times the runs. This is the best case. The real number is higher when a candidate is better on some tasks and worse on others. It uses the same condition as `compare` ([ADR 0021](adr/0021-the-changes-after-the-code-review-of-m3.md)).

The purpose is to tell a user, before any comparison, if a difference that they saw can be noise.

The report uses the tasks that are in all files and have two runs or more with a score. It gives the last two items only when 3 or more tasks have different scores between their runs. With fewer, the data cannot show the size of the noise, and the report says so. [ADR 0006](adr/0006-the-numbers-of-the-noise-report.md) has the exact definitions and the reason for this rule.

### What the interval is about

agentab treats the tasks as a sample of a kind of work. The interval says where the difference is for that kind of work, not only for the tasks in the files. This is the question of a team that changes an agent: "will the candidate be better on the work that comes next?"

The output says this in words: the verdict is for the kind of work that the tasks are a sample of. Some other tools answer a different question: is the candidate better on the tasks in these files? The interval for that question is narrower, because it has only the noise between the runs in it. For one pair of versions in the public results, a tool that answers for the tasks in the files gives a half width of 6.0 points, and the interval for the kind of work has a half width of about 8 points. A user who compares the two outputs must know that the questions are different.

This is the reason for the task as the unit. A candidate is usually better on some tasks and worse on others. Ten runs of one task say much about that task, and nothing about the other tasks. A method that counts each run as if it were a new task gives an interval that is too narrow. In the public results that method reports a difference in up to 19% of the comparisons where the mean difference is 0 by construction ([evidence](../validation/tau2/unit_check_output.txt)).

### The verdict rule

Let `low` and `high` be the ends of the interval of the difference. Let `margin` be the smallest difference that is important to the user, and `n` the number of tasks that the two versions share. Use the first rule that applies:

| Order | Condition | Verdict |
|---|---|---|
| 1 | The data cannot support a verdict: the two versions have the same file or the same runs (with a control, also when the candidate has the runs of the baseline), or `n` is less than 10, or no task has a difference between the two versions | `not known` |
| 2 | A margin is set, and the interval is fully between `-margin` and `+margin`, also when each of its ends moves out by `1.92 / n` | `not different` |
| 3 | The interval does not hold 0, and the exact test does not confirm it (a probability above 0.05) | `not known` |
| 4 | `low` is above 0 | `better` |
| 5 | `high` is below 0 | `worse` |
| 6 | All other cases | `not known` |

After these rules, lost runs can change a verdict to `not known` (see [Comparison quality](#comparison-quality)).

Rule 2 comes before the rules 3 to 5. Thus a small difference that is sure, but smaller than the margin, gives `not different`. The output always shows the difference and the interval, so the user sees it.

With no margin, rule 2 does not apply, and `not different` is not possible. There is no default margin. The unit of the margin is the point: `--margin 3` is a difference of 0.03 between two mean scores. The margin is a number from 0.1 to 100 with not more than one decimal place.

`not known` is a valid result. It comes with its cause, with the size of change that the data can show, and, when a margin is set, with the number of tasks that is necessary.

[ADR 0012](adr/0012-the-verdict-rule.md) has the reasons for the numbers.

### The control

The runs of the baseline are frequently older than the runs of the candidate. In that time the environment can change: the model behind an API, a tool, the scoring. Then a comparison of the candidate with the old runs measures the change of the version plus the change of the environment.

A control is a second set of runs of the baseline, made at the same time and in the same way as the runs of the candidate. The user gives it as a third file.

When a control is given:

- **The verdict comes from the candidate against the control.** These two ran in the same environment.
- **The baseline against the control is reported as drift.** These two are the same version at two different times. The drift, with its interval, tells the user how much the environment changed.

agentab does not use the control as a test that the old runs must pass. "No drift found" is not the same as "no drift", and a rule that goes on with the old runs when no drift is found gives false alarms.

### Comparison quality

Each output states how strong the evidence can be, from the shape of the data:

| Shape of the data | Statement |
|---|---|
| Same tasks, repeated runs, control | Strongest. The noise is measured, and the two sides ran in the same environment. |
| Same tasks, repeated runs | Strong. The noise is measured. agentab cannot see if the environment changed. |
| Same tasks, one run for each task | Valid, but the interval is wide. The noise is not measured separately. |

Lost runs are counted for each version and shown. The output also shows what the lost runs could change, not only their number: the difference with each lost run counted against the candidate, and the difference with each lost run counted for the candidate. When the verdict is not the same in these two cases as from the runs with a score, the verdict is `not known`. A difference of 5 points or more between the shares of lost runs of the two versions is a warning in the output, because the versions can fail in different ways. [ADR 0013](adr/0013-lost-runs-in-a-comparison.md) has the exact rules.

agentab cannot see a run that is not in a file, unless the file says that the run was planned (the field `run`, or the number of runs in the log of a runner). When the tasks of a version do not have the same number of runs, the output says so and asks the user to check that no run is missing.

## Output

Text for a person (see the example in the [README](../README.md)), JSON for a program (`--format json`), and an exit code:

| Exit code | Meaning |
|---|---|
| 0 | `better` or `not different` |
| 1 | `worse` |
| 2 | `not known` |
| 3 | Error: wrong usage (a wrong option included), input that cannot be read, or an error of the program ([ADR 0023](adr/0023-an-error-of-the-program.md)) |

The verdict names are in lower case in all outputs. The JSON output has the same content as the text output. A change of its fields is a breaking change after the first release.

The JSON output is made for a program that acts on it: a CI job, a release step, or an agent that changes prompts in a loop. When the verdict is `not known`, it has a field that says what to do next, with the numbers: the smallest change that the data can show, and the number of tasks for the margin.

[ADR 0017](adr/0017-the-interface-of-the-compare-command.md) has the arguments of the `compare` command, the lines of its text output, and the fields of its JSON output.

The `noise` command gives exit code 0 when it can report, and 3 for an error. It gives no verdict. [ADR 0009](adr/0009-the-interface-of-the-noise-command.md) has its arguments, the fields of its JSON output, and the line between an error and a warning.

## Limits

State these limits in the documents for users. Do not hide them.

- **agentab cannot see what the data do not show.** If the candidate ran in a different environment and there is no control, the verdict can be wrong.
- **The verdict is about the kind of work that the tasks are a sample of.** If the tasks are not like the real use of the agent, the verdict does not extend to the real use.
- **The scores are taken as true.** If a judge model gave the scores, the errors of the judge are not in the interval.
- **Lost runs are taken as lost by chance.** If a version loses runs more frequently on tasks that it would fail, the verdict is too good for that version.
- **Small changes need many tasks.** In the public data, a change of 3 points needs about 400 to 1,500 tasks with 4 runs each. With fewer tasks the verdict is `not known`. In three public data sets, agentab finds a measured difference of 10 points or more in 74 of 76 pairs of versions, and a difference below 5 points only with 500 tasks and 10 runs ([`validation/README.md`](../validation/README.md)).
- **The evidence from real data is for scores of 0 and 1.** No public data set was found that has scores between 0 and 1, repeated runs, and a license, and no public data set has a control. For these two cases the evidence is the simulation.
- **agentab is more careful than the planned rate.** The interval adds tasks that are not real for what the sample cannot show (few tasks that break), and an exact test must confirm it. In the simulation tests, a comparison of two versions with no difference gives `better` or `worse` in 1.9% of the cases with 100 tasks and in 3.4% with 400 tasks, on average. The first plan was 4.0% to 6.0% in the cells of the rule "not too careful", and 56 of these 80 cells are below it. A decision removed that floor, and a test for the cost of the method is in its place ([ADR 0019](adr/0019-the-cost-of-the-method-and-the-known-shape.md)). With 10 tasks it is 0.1% on average. A true difference is found less frequently than with a simple interval.
- **Lost runs can take the verdict away.** A score of 0 or 1 for each lost run is the worst case. With many lost runs, the verdict is `not known` almost always ([ADR 0013](adr/0013-lost-runs-in-a-comparison.md)).
- **One in twenty.** With a 95% interval, a comparison of two versions with no difference gives `better` or `worse` in about 5% of the cases. This is the planned false alarm rate.
- **Many comparisons add false alarms.** If you compare ten candidates, or you look at the result many times and stop when you like it, the false alarm rate is higher. agentab has no protection against this today. [ADR 0016](adr/0016-many-candidates.md) proposes one.

## Open questions

Each question gets an answer in an ADR before the code that depends on it is merged.

### Method

1. **The interval method.** Answer in [ADR 0011](adr/0011-the-interval-method.md): the interval of the Python package evalstats for repeated runs (Bonett-Price, with the task as the unit), with a larger weight for the added tasks, and an exact test as a second condition for `better` and `worse`. It passes C1, C2, C3, and C7 in all cells of the grid, the shapes of the review of M2 included ([ADR 0018](adr/0018-the-changes-after-the-review-of-m2.md)). The floor of the rule "not too careful" of [`testing.md`](testing.md) did not hold in 56 of its 80 cells. Answer in [ADR 0019](adr/0019-the-cost-of-the-method-and-the-known-shape.md): the method stays, the floor is removed, and a test for the cost of the method is in its place.
2. **The default margin.** Answer in [ADR 0012](adr/0012-the-verdict-rule.md): no default.
3. **Lost runs.** Answer in [ADR 0002](adr/0002-a-lost-run-is-not-a-score.md): a lost run is not a score, and there is no option that counts it as a failure. For a comparison: [ADR 0013](adr/0013-lost-runs-in-a-comparison.md).
4. **Dependencies.** Answer in [ADR 0003](adr/0003-no-dependency-for-the-noise-report.md) and [ADR 0011](adr/0011-the-interval-method.md): no dependency. The interval needs one point of the normal distribution, which is a constant.
5. **The order of the margin rule and the direction rules of the verdict.** Answer in [ADR 0012](adr/0012-the-verdict-rule.md): the margin first.
17. **Few tasks carry the difference.** A candidate can break a small share of the tasks and be a little better on many others, with the same mean score. The tasks that break are then rare in a sample, and a method can say `better` too frequently. The test grid has this case ([ADR 0010](adr/0010-the-test-grid-of-the-comparison.md), [ADR 0018](adr/0018-the-changes-after-the-review-of-m2.md)), and the interval is wider because of it ([ADR 0011](adr/0011-the-interval-method.md)). agentab cannot see from the data that a comparison is such a case, so it has no message for it. What it can say to the user is open.
18. **A shape above the limit, and what the invariant can promise.** The second review of M2 found a shape with no difference on average where agentab says `better` or `worse` in up to 7.1% of the comparisons: scores between 0 and 1 with almost no noise, and a third to a half of the tasks break fully ([ADR 0018](adr/0018-the-changes-after-the-review-of-m2.md)). Two reviews found shapes that the grid did not have, and each correction made the method more careful. A method that keeps the limit for each possible shape of scores between 0 and 1 exists, but it gives almost no verdicts with 100 tasks. Answer in [ADR 0019](adr/0019-the-cost-of-the-method-and-the-known-shape.md): the method stays, and the claim is "in each shape of the tests, with the known shape above it at not more than 8.0%". The shape is a set of 14 cells of the grid. If a review finds one more such shape, the same question comes again.
19. **"The smallest change" when few tasks carry the change.** The formula of [ADR 0015](adr/0015-what-is-missing.md) is for a change that is spread over the tasks. When few tasks carry all the change and each task has 4 runs or more, a change of that size is found in 64% to 70% of the comparisons, not in 80%. Answer in [ADR 0015](adr/0015-what-is-missing.md): the careful form (the largest variance that a change of that size can have between the tasks). It makes the number larger for each user, and a change that few tasks carry is then found in 85% to 90% of the comparisons.

### Interface

Decide each of these before the first golden file that it affects, because the golden files fix them:

6. The unit of `--margin` and of the word "points" for scores that are not 0 and 1. Answer in [ADR 0012](adr/0012-the-verdict-rule.md): a point is one hundredth of the range of the score, for all scores. agentab never changes a score to pass or fail. It uses a score of 0 or 1, and a score between 0 and 1, as it is ([ADR 0004](adr/0004-the-plain-format.md)).
7. The noise number for scores that are not 0 and 1 ("differ on 18% of the tasks" has a meaning only for pass and fail). Answer in [ADR 0006](adr/0006-the-numbers-of-the-noise-report.md): the mean difference between two runs of a task, in points. A score is from 0 to 1 ([ADR 0004](adr/0004-the-plain-format.md)).
8. What "the number of tasks that is necessary" refers to when no margin is set. Answer in [ADR 0015](adr/0015-what-is-missing.md): agentab gives no number of tasks then. It gives the smallest change that the data can show.
9. The pass rate of a version: the mean of the task means (the proposal, because it agrees with the difference), or the mean of all runs. Answer in [ADR 0006](adr/0006-the-numbers-of-the-noise-report.md): the mean of the task means.
10. The limit for the warning about lost runs. Answer in [ADR 0013](adr/0013-lost-runs-in-a-comparison.md): a difference of 5 points between the shares of lost runs of the two versions.
11. The line between an error (exit code 3) and `not known`. Proposal: a file that cannot be read, an empty file, a wrong line, and two files with no shared task are errors. Shared tasks that cannot support an interval give `not known`. Answer for the input and for `noise` in [ADR 0004](adr/0004-the-plain-format.md), [ADR 0005](adr/0005-several-files-for-one-version.md), and [ADR 0009](adr/0009-the-interface-of-the-noise-command.md). For `compare`: [ADR 0014](adr/0014-the-checks-between-the-sides.md).
12. A line that has a `score` and also `"lost": true`. Answer in [ADR 0002](adr/0002-a-lost-run-is-not-a-score.md): an error.
13. The checks of `agent` and `version`: which are errors and which are warnings (the proposal is in the table of the section about identity). Answer for one version in [ADR 0005](adr/0005-several-files-for-one-version.md): more than one value is an error. The checks between the baseline, the candidate, and the control: [ADR 0014](adr/0014-the-checks-between-the-sides.md).
14. **Many candidates.** A loop that tries 20 candidates (for example 20 prompts) and keeps the best one selects noise. Proposal: an option where the user gives the number of candidates that were tried, and agentab makes the interval wider for it. [ADR 0016](adr/0016-many-candidates.md) proposes the option `--candidates N`. It is not in the code.

### Later

15. **Other measures.** Cost and duration for each run are as important as the score for many decisions. The first version compares the score only. What a comparison of cost needs: a field in the input, with a unit that the user gives (many runners give tokens, not money). A method of its own, because a cost has no upper limit and a long tail (one run can cost many times the median run), and the interval of [ADR 0011](adr/0011-the-interval-method.md) is for a score from 0 to 1. A rule for lost runs, which have no cost or a part of a cost. Two results and not one verdict, because "better and more expensive" is a decision of the user. And real data: of the three public data sets, one has a cost for most versions.
16. **Tasks that are not shared.** Results from live traffic have different tasks for each version. That needs a method without pairs. It is not in the first version.
