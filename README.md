# agentab

Compare two versions of an AI agent on the same tasks: the version that you have now (the **baseline**) and the new version (the **candidate**). agentab tells you if the candidate is better, worse, or not different, by how much, and how sure it is.

It separates a real change from the normal variation between runs. It says "not known" when the data are not sufficient.

> **Status: the two commands work, and there is no release yet.** `agentab compare` gives the verdict, and `agentab noise` shows the noise of one version. The method of `compare` is tested on simulated data and on three public data sets. It was developed with one of them. It is more careful than the planned rate, and one known shape of data gives verdicts a little too frequently (see [Limits of the comparison](#limits-of-the-comparison)). The numbers on this page are real, and you can reproduce them now (see [Reproduce the numbers](#reproduce-the-numbers)).

## The problem

An agent does not give the same result each time. Run the same version on the same tasks two times, and the scores are different.

We measured this on public results: 17 agent versions, 97 tasks, 4 runs for each task, each result checked by code. (104 of the 6,596 runs have no result because of infrastructure errors.)

| What we measured | Result |
|---|---|
| Tasks where two runs of the **same** version give a different result | 10% to 24% (median 17%) |
| Two single runs of the **same** version: the pass rates differ by 3 points or more | in 53% of the comparisons |
| Two single runs of the **same** version: the pass rates differ by 5 points or more | in 26% of the comparisons |

Thus, when you change a model, a prompt, or a tool and the score moves by 3 points, you cannot tell if your change did that. One run against one run shows a difference of that size in about half of the cases, with no change at all.

## Compare two versions

Run your eval with the baseline and with the candidate on the same tasks, two times or more for each. Give agentab the result files ([The input](#the-input) has the formats). Each file is one execution of the eval, so four files give four runs for each task.

```
$ agentab compare --baseline base/run0.jsonl base/run1.jsonl base/run2.jsonl base/run3.jsonl \
                  --candidate cand/run0.jsonl cand/run1.jsonl cand/run2.jsonl cand/run3.jsonl

  verdict      better
  difference   +9.0 points   (95% interval: +0.2 to +17.2)
  pass rate    39.7% -> 48.7%
  baseline     version claude-opus-4-8_sierra_2026-08-04
  candidate    version claude-opus-5_sierra_2026-08-04
  tasks        97 shared by the baseline and the candidate, 4 runs for each task
  noise        two runs of one version differ on 17% (baseline) and 19% (candidate) of
               the tasks
  quality      same tasks, repeated runs, no control. Strong: the noise is measured.
               agentab cannot see if the environment changed.
  note         The verdict and the interval are for the kind of work that the tasks are
               a sample of, not only for the tasks in the files.
```

This is the real output for a pair of versions from the public results ([Reproduce the numbers](#reproduce-the-numbers) shows how to get the files). The names of the folders are shorter here.

There are four verdicts:

| Verdict | Exit code | Meaning |
|---|---|---|
| `better` | 0 | The candidate is better. The interval tells you by how much. |
| `worse` | 1 | The candidate is worse. |
| `not different` | 0 | Any difference is smaller than your margin. Possible only when you set a margin. |
| `not known` | 2 | The data cannot tell. agentab gives the cause, and what is missing. |

An error gives exit code 3 and no report: a wrong option, input that is not a comparison, or an error of the program. A fault that the Go runtime cannot catch (for example, no memory left) ends the program with exit code 2 and no report. A program that must be sure reads the verdict from the JSON output and not only the exit code ([ADR 0023](docs/adr/0023-an-error-of-the-program.md)).

**The margin** is the smallest difference that is important to you, in points: `--margin 3` is 3 points. It is a number from 0.1 to 100. There is no default. With a margin, a `not known` says how many tasks are necessary. This is the real output for a second pair, where the versions are almost the same:

```
$ agentab compare --baseline ... --candidate ... --margin 3

  verdict      not known
  cause        The interval holds 0 and it is not inside the margin. With these data,
               the candidate can be better, worse, or not different.
  difference   -0.5 points   (95% interval: -6.0 to +5.0)
  pass rate    40.2% -> 39.7%
  margin       3.0 points
  ...
  missing      The smallest change that these data can show: 11.7 points.
               To show a change of 3.0 points (the margin): about 624 tasks with the
               runs of these files. More runs for each task make only the noise
               smaller. agentab gives no number of runs.
```

**The control.** The runs of the baseline are frequently older than the runs of the candidate, and the environment can change in that time (the model behind an API, a tool, the scoring). Run the baseline again together with the candidate, and give these new runs with `--control`. The verdict then comes from the candidate against the control, and the output shows the drift: the old runs of the baseline against the new runs.

**`--format json`** gives the same report as JSON. For `not known`, the field `next` has the next step and the numbers. Thus a CI job, a release step, or an agent that tunes prompts can act on the verdict. [ADR 0017](docs/adr/0017-the-interface-of-the-compare-command.md) has all fields.

### What agentab does with the data

- **The task is the unit.** agentab takes the mean score of the runs of each task for each version, then one difference for each task. Ten runs of one task do not count as ten tasks.
- **Tasks that only one version has are not used.** They are counted and shown.
- **Lost runs are not scores.** The output also shows the difference with each lost run counted against the candidate, and for the candidate. If the verdict is not the same in these two cases, the verdict is `not known`.
- **`not known` by rule:** fewer than 10 tasks, no task with a difference between the two versions, or the same file (or the same run of a runner) for the two versions. With a control, this is also so when the files of the baseline are given again as the candidate.
- **An exact test for few tasks.** When the interval does not hold 0, agentab also exchanges the two versions on each task in all possible ways and counts how frequently a difference of this size comes by chance. If that is more than 5%, the verdict is `not known`. An interval alone says `better` or `worse` too frequently when few tasks carry the difference.
- **Warnings:** the same `version` for the two sides, a different `agent`, a large difference in lost runs, tasks with different numbers of runs, and 5% or more of the tasks of one version that the other version does not have. If a runner writes no result for a task that failed, agentab cannot see it: give each version a result for each task.

### Limits of the comparison

- **The verdict is for the kind of work that the tasks are a sample of.** The interval is wider than the interval of a tool that answers only for the tasks in the files. If your tasks are not like the real use of the agent, the verdict does not extend to the real use.
- **agentab is more careful than the planned 5%.** The interval adds to the data what a sample cannot show: a candidate that breaks few tasks and is a little better on many others. In the simulation tests with no true difference, agentab says `better` or `worse` in 1.9% of the comparisons with 100 tasks, and in 3.4% with 400 tasks (the mean of 140 shapes of data for each). On public results of three benchmarks it is 1.3% to 3.9%, before the rule for lost runs takes more verdicts away. The first plan of the tests had a floor against a method that is too careful (4.0% or more in 80 shapes). The method is below it in 56 of these shapes, and no method that was tried keeps the floor and the limit for false alarms together. A decision removed the floor and put a test for the cost in its place ([ADR 0019](docs/adr/0019-the-cost-of-the-method-and-the-known-shape.md)). So a true difference is found less frequently than with a simple interval. With 100 tasks and a true difference of 10 points, agentab says `better` or `worse` in about 73% of the comparisons (the mean of 70 shapes of data in the simulation). With 50 tasks: 33%. With 20 tasks: 2.5%.
- **One known shape of data is above the planned rate.** A review found it, and the method did not change for it. The scores are between 0 and 1 with almost no noise, a third to a half of the tasks go from 1 to 0, and all others get better by the amount that keeps the mean the same. An exact calculation for each number of tasks from 10 to 110 gives this: for 32 of these 101 numbers of tasks, agentab says `better` or `worse` in more than 6.0% of the comparisons, and the highest rate is 7.1%. Most of the 32 are from 15 to 59 tasks, and the largest is 103. The limit of the tests is 6.0% for all other shapes, and 8.0% for this one. With some noise in the scores (a standard deviation of 0.05), the rate is below 6.0%. With scores of pass and fail, the rate was below 6.0% in measurements with 10 to 100 runs for each task. With 200 runs or more it was above 6.0% for some numbers of tasks (up to 6.7%): the pass rate of a task is then a score with almost no noise, and the shape applies again. The simulation has two shapes with 200 runs for each task ([ADR 0019](docs/adr/0019-the-cost-of-the-method-and-the-known-shape.md)).
- **"The smallest change" and the number of tasks are careful.** agentab calculates them for the case where few tasks carry all the change (they go from pass to fail in all runs). For a change that is spread over the tasks, the numbers are larger than necessary, above all with many runs for each task. More runs do not make these numbers much smaller. agentab gives no number of runs: more runs make only the noise smaller, and the data of one comparison do not show well if more runs are sufficient ([ADR 0022](docs/adr/0022-the-number-of-runs-goes-out-of-compare.md)).
- **Small changes need many tasks.** In public results, 97 tasks with 4 runs each can show a change of 9.8 to 16.5 points (the number depends on the pair of versions), and 500 tasks with 10 runs each can show a change of 2.3 to 4.5 points. A smaller change gives `not known` in most comparisons. [What real results show](#what-real-results-show) has the numbers.
- **It cannot see a change of the environment** unless you give a control.
- **Many comparisons add false alarms.** If you compare 20 candidates and keep the best one, or you look many times and stop when the result is good, the rate of false alarms is higher than 5%. agentab has no protection against this today. Run the winner again against the baseline, with new runs.
- **Lost runs are counted in the worst case.** With many lost runs the verdict is `not known` almost always.
- **It takes the scores as true.** If a judge model gave the scores, its errors are not in the interval.
- **It was developed with one public data set and checked on two more.** All three have scores of pass and fail. No public data set was found that has scores between 0 and 1, repeated runs, and a license. For such scores the evidence is the simulation, and real pairs whose differences the tests change to values between 0 and 1.
- **It does not compare cost or duration.** It compares the score only.

## See the noise of one version

Run your eval two times or more with the same version, and give agentab the result files.

```
$ agentab noise run0.jsonl run1.jsonl run2.jsonl run3.jsonl

  version      claude-opus-4-8_sierra_2026-08-04
  tasks        97, 4 runs for each task
  pass rate    39.7%
  noise        two runs differ on 17% of the tasks
               31% of the tasks pass in some runs and fail in others
  one run against one run, with no change at all
               a difference of 3 points or more in 54% of the cases
               95% of the differences are 8.2 points or less
  the smallest change that a comparison on these tasks could show, in the best case
               7.4 points with the runs in these files
               6.1 points with two times the runs
```

This is the real output for one version from the public results ([Reproduce the numbers](#reproduce-the-numbers) shows how to get these four files). It tells you if a difference that you saw can be noise. The last lines are an estimate of what these tasks can show at best: with 97 tasks and 4 runs for each task, a comparison finds a change of about 7 points in 80% of the cases, and it finds a smaller change less frequently.

Other tools also report the noise between runs. This command is the first step to the comparison. It is not the part of agentab that is new.

### The input

agentab reads two formats, and it finds the format of each file from its content:

- **A plain file**: one JSON object for each run, one for each line. A score is a number from 0 to 1.

  ```json
  {"task": "refund-017", "score": 1}
  {"task": "refund-018", "score": 0}
  {"task": "refund-019", "lost": true}
  ```

  A run is lost when it has no score because of a fault outside the agent. A lost run is counted and shown, and it is not used as a score. Write a line with `"lost": true` for a run that gave no result. If you leave the run out, agentab cannot see it. The optional fields are `run`, `agent`, and `version`. A field that is on a line two times is an error.

- **The JSON log of [Inspect AI](https://inspect.aisi.org.uk/)**. Write the log as JSON with `inspect eval --log-format json`, or convert a log that you have with `inspect log convert --to json --output-dir DIR FILE`. agentab cannot read the default `.eval` file. The log must have one scorer. If an eval stopped and you ran it again with a retry, give only the log of the retry: it has all runs, and agentab stops when two logs have the same runs.

Each file is one execution of the eval, so four files give four runs for each task. One file with more than one run for each task is also accepted. [`docs/design.md`](docs/design.md) has all rules.

For the `noise` command, `--format json` gives the same report as JSON for a program, and the exit code is 0 for a report and 3 for an error.

### Limits of the noise report

- It needs two runs or more for each task. With two runs, a task that changes its result in few runs can look stable.
- It gives the last four numbers only when 3 or more tasks have different results between their runs. With fewer, the data cannot show the size of the noise, and the report says so.
- "The smallest change" is the best case: a candidate that changes each task by the same amount. The real number is higher.
- The tests of the noise report are for the size of 95% of the differences and for the share "3 points or more". The share is not too low, and it is correct to 1 point where the data show the noise well (100 tasks or more, and a pass rate that is not near 0% or 100%). When few tasks have noise, it is too high on average, by up to 12 points in the simulation. "The smallest change" of this report is the best case. A test checks that it uses the same condition as the comparison, and no test in the repository checks it against the truth. The `compare` command gives the number for a real pair of versions, and that number has a test.
- It takes the scores as true, and it takes lost runs as lost by chance.

## What agentab does not do

- It does not run your agent. Use your own runner (your eval tool), and give agentab the result files.
- It does not write tasks or score answers. Each run must already have a score.
- It does not split traffic and it does not control a release.
- It does not store data and it has no dashboard.

agentab reads files and gives a verdict. You decide what to do with the verdict.

## How agentab earns your trust

A tool that gives verdicts must prove them.

- **The task is the unit.** Ten runs of one task do not count as ten tasks. This is important: in the public results, a method that counts runs as tasks reports a difference in up to 19% of the comparisons where there is none on average. You can reproduce this number.
- **Each claim has a test before it is on this page as a fact.** The main one: when the candidate is not better and not worse on average, agentab says `better` or `worse` in not more than about 5% of the comparisons. A simulation with 2,280 shapes of data tests it (`make prove`, about 5 minutes): few and many tasks, one and many runs, scores near 0 and near 1, lost runs, a change of the environment, and a candidate that breaks few tasks and is a little better on many others. In each shape with no true difference, agentab says `better` or `worse` in not more than 5.0% of 10,000 comparisons. The exception is the known shape in [Limits of the comparison](#limits-of-the-comparison): 5.7% to 7.6% in its 14 shapes. [ADR 0011](docs/adr/0011-the-interval-method.md) has the results of the methods that were not selected.
- **The same test on real results.** Three public data sets: 36 agent versions and 152 pairs of versions, on three benchmarks. The design did not see two of the data sets: their checks and limits were written before a script read a score, and the first output is the recorded output, with one exception that [`validation/README.md`](validation/README.md) states. The runs of a version are divided into two parts and compared: agentab says `better` or `worse` in 1.3% to 2.9% of the comparisons, by data set (180,000 comparisons in all). Real pairs with the versions exchanged at random on each task: 2.4% to 3.9% (760,000 comparisons). The limit is 6.0%. These rates are for the verdict before the rule for lost runs, which is the larger count. The shapes of the 152 real pairs are also shapes of the simulation, with the highest rate at 5.1% ([`validation/README.md`](validation/README.md)).
- **An independent review looks for wrong verdicts.** A reviewer who did not write the code looks for data that give a confident wrong verdict. The review of the comparison found three such shapes of data. The method changed, and the shapes are now part of the simulation. A second review of the new method found two more. One is corrected, and one is the known shape in [Limits of the comparison](#limits-of-the-comparison) ([ADR 0018](docs/adr/0018-the-changes-after-the-review-of-m2.md)). The same review found that "the smallest change" was too small when few tasks carry the change. That number now has the careful form. A third review, of the checks on real data, found no wrong verdict. It found that the known shape is wider than this page said, and that a task with very many runs could stop the command with an error of the program. The two are corrected: the known shape is described with its real extent, and the error of the program has a test. The third review and a fourth review, of the corrections, also found data for which a number of an earlier form of the output was wrong: the number by which agentab said to multiply the runs. The calculation of that number changed after each of the two reviews, and it could still be wrong. A decision removed the number: agentab gives no number of runs ([ADR 0022](docs/adr/0022-the-number-of-runs-goes-out-of-compare.md)). The fourth review found no wrong verdict.
- **A second implementation checks the numbers.** A Python script in [`validation/`](validation/), with no shared code, has the full method. For each of the 152 pairs, agentab gives the same difference, the same interval, the same verdict, and the same cause. For each of the 36 versions, it gives the same numbers of the noise report. An older script, written before the Go code, gives the difference and its standard error for five pairs, and agentab agrees to 5 decimal places ([`validation/README.md`](validation/README.md)).
- **`not known` is a valid answer.** agentab does not give a verdict that the data cannot support.
- **What is not proved:** the planned rate does not hold in the known shape above the limit (see [Limits of the comparison](#limits-of-the-comparison)). No real data with scores between 0 and 1, and no real data with a control, were tested. The simulation has the shapes that people thought of. Two reviews found shapes that it did not have, and a third review found that the known shape is wider than the second review knew. The third and the fourth review each found data for which a number of runs that agentab gave was wrong, and that number is removed. "The smallest change" and the number of tasks have the simulation and the real pairs as their test (claim C5). A next review can find more.

[`docs/testing.md`](docs/testing.md) describes the full method. [`docs/design.md`](docs/design.md) describes the design and its limits.

### What real results show

The pairs of versions of the three public data sets, by the size of the measured difference, and how many of them get `better` or `worse`:

| Measured difference | 97 tasks, 4 runs (65 pairs) | 89 tasks, 5 runs (21 pairs) | 500 tasks, 10 runs (66 pairs) |
|---|---|---|---|
| below 5 points | 0 of 26 | 0 of 4 | 10 of 18 |
| 5 to 10 points | 5 of 18 | 0 of 4 | 6 of 6 |
| 10 points or more | 20 of 21 | 12 of 13 | 42 of 42 |

- With about 90 tasks and 4 or 5 runs, agentab finds a difference of 10 points or more almost always, and a difference below 5 points never. With a margin of 5 points it never says `not different`: the data cannot show that.
- With 500 tasks and 10 runs, it says `not different` for 10 pairs with a margin of 5 points, and it gives a verdict for 65 of the 66 pairs.
- These pairs are different models and scaffolds. The change that you test can be smaller. Use `agentab noise` to see what your tasks can show.
- The rule for lost runs changes a verdict to `not known` in 11 of the 88 pairs that have a lost run and a verdict of `better` or `worse` before the rule.

## Reproduce the numbers

The numbers on this page come from the scripts in [`validation/`](validation/). The scripts of the first data set are in [`validation/tau2/`](validation/tau2/). They need Python 3 and `curl`, and no other package.

```sh
sh validation/tau2/reproduce.sh
```

The script downloads the public results (about 3 MB), runs the checks (about 3 minutes), and compares the outputs with the recorded outputs in the repository. [`validation/README.md`](validation/README.md) explains the data and the outputs.

To run all checks on real results, on the three public data sets (it needs Go, it downloads about 9 MB, and it takes about 45 minutes):

```sh
make validate
```

To get the reports of agentab for the same data, you need Go 1.25 or later:

```sh
make build
sh validation/tau2/noise_check.sh
bin/agentab noise validation/tau2/out/plain/claude-opus-4-8_sierra_2026-08-04/run*.jsonl
bin/agentab compare --baseline validation/tau2/out/plain/claude-opus-4-8_sierra_2026-08-04/run*.jsonl \
                    --candidate validation/tau2/out/plain/claude-opus-5_sierra_2026-08-04/run*.jsonl
```

The second command (`noise_check.sh`) converts the public results to plain files, one folder for each version, runs `agentab noise` on each of the 17 versions, and compares the numbers with the reference. The third command prints the noise report of this page. The fourth command prints the comparison at the top of this page.

To run the checks of `compare` on the public results (the second implementation, and the 40,000 comparisons with no true difference, about 2 minutes):

```sh
sh validation/tau2/compare_check.sh
```

## Status

| Step | State |
|---|---|
| Design and test method | Written, open for comments |
| Check of the existing tools | Done |
| `agentab noise`, with a reader for the JSON log of Inspect AI | Works. Not released. |
| `agentab compare` | Works. Not released. |
| Proof on public data | Done for three data sets |
| First release | Planned |
| More readers | After the release, by request |

## License

[Apache License 2.0](LICENSE)
