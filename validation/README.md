# Validation

This folder holds the evidence for the numbers in the documents. It also holds a second, independent implementation of the comparison, and the checks that compare agentab with it. The scripts use the words of the data source: a submission is a version, and a trial is a run.

The checks use public results of three benchmarks. The first sections are about the first data set and its reference check. [The three data sets](#the-three-data-sets) and [The results on the three data sets](#the-results-on-the-three-data-sets) are about all of them. `make validate` runs all checks.

## `tau2/`: the reference check on public results

The data are public results of [tau2-bench](https://github.com/sierra-research/tau2-bench), domain `banking_knowledge`: 17 agent versions, 97 tasks, 4 runs for each task. The benchmark checks each result with code, so each run has a true pass or fail. 104 of the 6,596 runs have no result because of infrastructure errors. Two versions have most of them (53 and 41).

The data are not in this repository. `fetch.sh` downloads the small result index of each version (about 170 KB each). Each index holds the task definitions and one record for each run. The scripts read the description of the benchmark setup and, for each run, the task identifier, the reward, the cost, and the duration. The index has no conversation text.

| File | Purpose |
|---|---|
| `reproduce.sh` | Does all steps and compares the outputs with the recorded outputs. |
| `fetch.sh` | Downloads the result indexes into a folder. |
| `check.py` | The reference check. Python standard library only. |
| `one_run_trap.py` | Measures the difference between two single runs of the same version. |
| `unit_check.py` | Compares two methods where the mean difference is 0 by construction: the task as the unit, and each pair of runs as the unit. |
| `check_output.txt`, `one_run_trap_output.txt`, `unit_check_output.txt` | The recorded outputs. |
| `to_plain.py` | Converts one result index to the plain format of agentab: one file for each run number. With a list of tasks, it writes only these tasks. |
| `noise_check.sh`, `noise_check.py` | Run `agentab noise` on each version and compare the numbers with the recorded outputs. |
| `noise_check_output.txt` | The recorded output of `noise_check.py`. |
| `compare_check.sh`, `compare_check.py` | Run `agentab compare` on pairs of versions: against the second implementation, and where the mean difference is 0 by construction. |
| `compare_check_output.txt` | The recorded output of `compare_check.py`. |
| `prepare.py`, `checks.sh` | Convert all 17 versions, and run the checks of `checks/` on all versions and on all pairs of versions that ran in the same conditions. |
| `prepare_output.txt`, `noise_output.txt`, `pairs_output.txt`, `invariant_output.txt`, `cells_output.txt` | The recorded outputs of `checks.sh`. |
| `readme.sh`, `readme_output.txt` | Run the three commands that the README and `docs/guide.md` show, and compare what they print with the recorded output. The test `readme_test.go` compares these pages with this recorded output. |
| `other_tools_output.txt` | The intervals of two other tools for three pairs. No script of this repository makes it ([Two other tools on the reference pairs](#two-other-tools-on-the-reference-pairs)). |

Run it:

```sh
sh validation/tau2/reproduce.sh
```

It takes about 3 minutes. The scripts use fixed seeds. If the public data did not change, the outputs are the same as the recorded outputs, and the script says so.

## The noise report of agentab against the reference

```sh
sh validation/tau2/noise_check.sh
```

It needs Go, and it takes about 20 seconds. For each of the 17 versions it compares the noise report of agentab with the reference numbers. `noise_check.py` also calculates "one run against one run" again, exactly, with fractions. That is a second implementation of that part.

| Numbers | Result |
|---|---|
| Tasks, lost runs, pass rate (limit 0.1 points), tasks with pass and fail, tasks where two runs differ (limit 1 point), against `check.py` | 17 of 17 versions inside the limits |
| One run against one run, against the exact calculation with fractions | 17 of 17 versions the same to 0.001 points |
| One run against one run (limit 1 point), against `one_run_trap.py` | 14 of 17 versions inside the limit |

The limits are applied to the recorded numbers as they are. Most of the recorded numbers are rounded to a whole percentage, and no part of a limit is added for that.

The three versions outside the limit (by 1.1 to 1.8 points) show the error of `one_run_trap.py`, not an error of agentab. That script uses 4,000 random draws, so its shares have an error of about 0.8 points, and its output is rounded. For these three versions, `noise_check.py` runs the same method with 100,000 draws, and the result then agrees with agentab to 0.2 points. The recorded output shows the numbers.

## The comparison of agentab against the reference

```sh
sh validation/tau2/compare_check.sh
```

It needs Go, and it takes about 2 minutes. It starts the `agentab` command about 40,000 times, each time on files that the script writes.

**The second implementation.** `check.py` gives the difference and its standard error for 5 pairs of versions (the lines `Exact values` of `check_output.txt`). agentab gives the same two numbers to 5 decimal places for the 5 pairs. The reference uses the tasks that have two runs or more with a score in each of the two versions, so the converter gets these tasks as a filter. For 4 pairs these are all 97 tasks. For the pair `gpt-5-5` and `gpt-5-6-sol` they are 93 tasks. Without the filter, agentab uses 96 tasks for that pair (each task that has a run with a score in the two versions), and gives +2.1 points where the reference gives +3.0 on its 93 tasks.

**The interval is not the same, on purpose.** The reference uses the difference plus and minus 1.96 standard errors. agentab uses the interval of [ADR 0011](../docs/adr/0011-the-interval-method.md), which is wider, with a centre that is nearer to 0:

| Pair | Difference | Interval of the reference | Interval of agentab | Verdict of agentab (no margin) |
|---|---|---|---|---|
| `claude-opus-4-8` to `claude-opus-5` | +9.0 | +1.1 to +16.9 | +0.2 to +17.2 | `better` |
| `claude-opus-4-7` to `claude-opus-4-8` | -0.5 | -4.6 to +3.6 | -6.0 to +5.0 | `not known` |
| `gpt-5-5` to `gpt-5-6-sol` (96 tasks, 43 lost runs) | +2.1 | (93 tasks: -2.1 to +8.1) | -4.4 to +8.4 | `not known` |
| `grok-4-fast` to `grok-4-1-fast` | -1.8 | -5.9 to +2.3 | -7.2 to +3.8 | `not known` |
| `claude-opus-5` to `qwen3-8-max` | +6.4 | -0.6 to +13.5 | -1.6 to +13.9 | `not known` |

**The invariant on real results.** The two comparisons of `unit_check.py`, where the mean difference is 0 by construction, with 5,000 comparisons for each line. For each comparison, the script starts the agentab command one time.

| Comparison | agentab says `better` or `worse` | The interval of the reference excludes 0 |
|---|---|---|
| A version against itself, 4 versions, 20,000 comparisons | 1.3% (0.7% to 1.7% for one version) | 5.4% |
| A real pair with exchanged versions, 4 pairs, 20,000 comparisons | 1.8% (0.6% to 3.4% for one pair) | 5.8% |

The limit is 6.0% over all comparisons of one type ([`docs/testing.md`](../docs/testing.md)). agentab is far below the planned 5%: with 74 to 97 tasks it is much more careful than the plan ([ADR 0011](../docs/adr/0011-the-interval-method.md) has the reason and the options). In these 40,000 comparisons, the interval does not hold 0 in 624, and the exact test confirms each of them.

**The rule for lost runs.** agentab compares all 136 pairs of the 17 versions. In 91 pairs, one of the two versions has a lost run. In 63 of these 91, the interval from the runs with a score excludes 0. The rule for lost runs ([ADR 0013](../docs/adr/0013-lost-runs-in-a-comparison.md)) changes the verdict to `not known` in 5 of the 63. Of all 136 pairs, 92 have the verdict `better` or `worse`. Some of these pairs ran with different commits of the benchmark, so their verdicts are not results about the versions. They only show how frequently the rule changes a verdict on real data.

## All checks on real data with one command

```sh
make validate
```

It runs the three scripts above and `tau2/readme.sh`, and then `checks.sh` of each of the three data sets below. Each script compares its outputs with the recorded outputs. The command fails when an output is different, and when a check of `checks/` or `tau2/compare_check.py` gives an exit code that is not 0 (a number is outside its limit). The exit code of `tau2/noise_check.py` is not used: it is 1 today, because 3 versions are outside its limit against the reference script, and the recorded output has the reason. It needs Go, Python 3, and `curl`, and no other package. The first run needs the network and downloads about 9 MB. It takes about 45 minutes. It is not a part of `make check`.

## `simulation/`: the summary of the simulation

| File | Purpose |
|---|---|
| `prove.sh` | Runs all cells of the simulation tests (`make prove`), prints the rates of each cell, and compares the summary lines with the recorded output. It fails when a test fails, and when the summary is different. It needs Go only. About 5 minutes. |
| `summary_output.txt` | The recorded summary: the number of cells, the range of the rate of `better` or `worse` for each set of cells with no difference on average, the rates by the number of tasks, the cost of the method, and the exact rates of the known shape. The numbers of the simulation in the README and its pages come from this file. |

The simulation uses fixed seeds, so the summary is the same on each run. A summary that is different after a change of the statistics is a result: read it, and record it on purpose.

## `checks/`: all versions and all pairs of a data set

The checks above use 4 versions and 5 pairs of one data set. The scripts of `checks/` take each version and each pair of a data set in the plain format. They are the same for each data set. [ADR 0020](../docs/adr/0020-the-proof-on-real-data.md) has the reasons.

| File | Purpose |
|---|---|
| `second.py` | A second implementation of the comparison and of the noise report, with no code of agentab: the interval, the exact test (with whole numbers), the verdict rule, the rule for lost runs, and the noise numbers. |
| `noise.py` | Runs `agentab noise` on each version and compares the numbers with `second.py`. |
| `pairs.py` | Runs `agentab compare` on each pair, with no margin and with a margin of 5 points, and compares the numbers, the verdict, and the cause with `second.py`. Then it counts the verdicts by the size of the measured difference, it measures the cost of the rule for lost runs, and it runs two cases: the same files on the two sides, and a version with no line for its lost runs. |
| `invariant.py` | The invariant through the command. A version against itself, for each version. A real pair with exchanged versions, for each pair. 5,000 comparisons for each line, and one start of the command for each comparison. |
| `cells_input.py` | Writes the scores of each pair to one file for the Go test `TestRealData`. |
| `run.sh` | Runs all of these on one data set and compares the four outputs with the recorded outputs. It fails when an output is different. It also fails when a check gives an exit code that is not 0, so an output with a number outside its limit cannot become a recorded output that passes. |
| `changes_output.txt` | The four changes of the statistics that the tests must find ([`docs/testing.md`](../docs/testing.md), layer 5), each in a scratch copy of the code, and the tests and checks that fail with each change. No script of this repository makes it, and `make validate` does not check it. |

`TestRealData` is in `internal/compare/real_test.go`. It uses the real pairs as cells of the simulation of [`docs/testing.md`](../docs/testing.md), with the limits of the grid. It runs only when the environment variable `AGENTAB_REAL` names the file of `cells_input.py`.

A pair is two versions that ran in the same conditions. The baseline is the first of the two in the order of the names. The checks give agentab the data as a user gives them: all tasks, all runs, and a lost run as a lost run.

## The three data sets

| | First: `tau2/` | Second: `swebench/` | Third: `terminalbench/` |
|---|---|---|---|
| Benchmark | tau2-bench, domain `banking_knowledge` | SWE-bench Verified | Terminal-Bench 2.0 |
| Versions | 17 models with one agent | 12: the scaffolds nano-agent and R2E-Gym, each with 3 models and 2 temperatures | 7 models with the agent Terminus 2 |
| Tasks and runs | 97 tasks, 4 runs | 500 tasks, 10 runs | 89 tasks, 5 runs |
| Pairs | 65: the versions that ran with the same commit of the benchmark and the same setup | 66: all pairs | 21: all pairs |
| Lost runs | 104 of 6,596 | 134 of 60,000 | 72 of 3,115 |
| Scores | 0 or 1, by code | 0 or 1, by the tests of the task | 0 or 1, by the test script of the task |
| Role | The method was developed with it | The design did not see it | The design did not see it |

**The first data set** is the public result files of [tau2-bench](https://github.com/sierra-research/tau2-bench) for the domain `banking_knowledge`. The papers are "tau-Knowledge: Evaluating Conversational Agents over Unstructured Knowledge" by Quan Shi, Alexandra Zytek, Pedram Razavi, Karthik Narasimhan, and Victor Barres (2026, [arXiv 2603.04370](https://arxiv.org/abs/2603.04370)) for the domain, and "tau2-Bench: Evaluating Conversational Agents in a Dual-Control Environment" by Victor Barres, Honghua Dong, Soham Ray, Xujie Si, and Karthik Narasimhan (2025, [arXiv 2506.07982](https://arxiv.org/abs/2506.07982)) for the benchmark. The titles have the Greek letter tau. The repository of the benchmark has the MIT license (copyright 2025 Sierra Research). No license sentence was found for the result files, which are in the public storage of the benchmark. This repository has no copy of them: it has only the numbers that the scripts calculate.

**The second data set** is the results of the paper "On Randomness in Agentic Evals" by Bjarni Haukur Bjarnason, André Silva, and Martin Monperrus (2026, [arXiv 2602.07150](https://arxiv.org/abs/2602.07150)). The source is the Hugging Face dataset [`ASSERT-KTH/agentic-evals-artifacts`](https://huggingface.co/datasets/ASSERT-KTH/agentic-evals-artifacts), with the license CC BY 4.0. `fetch.sh` downloads the 120 report files of the scoring program of SWE-bench (about 49 KB each) at one fixed revision. A report has the lists of the task identifiers by outcome, and no patch and no log. The data are not changed and are not in this repository.

**The third data set** is the 7 submissions of the agent Terminus 2 to the leaderboard of Terminal-Bench 2.0. The source is the Hugging Face dataset [`harborframework/terminal-bench-2-leaderboard`](https://huggingface.co/datasets/harborframework/terminal-bench-2-leaderboard), with the license Apache-2.0. The paper of the benchmark is "Terminal-Bench: Benchmarking Agents on Hard, Realistic Tasks in Command Line Interfaces" by Mike A. Merrill, Alexander G. Shaw, Nicholas Carlini, and others (2026, [arXiv 2601.11868](https://arxiv.org/abs/2601.11868)). `fetch.sh` downloads the 8 result files of the jobs at one fixed revision. The versions ran at different times, from 2026-01-27 to 2026-02-17. Two versions ran on the same date, and the jobs of two others have one date in common (`terminalbench/lost_runs_output.txt`).

Each folder has `fetch.sh`, `to_plain.py` (the converter, with its rules in the header), `checks.sh`, and the recorded outputs. `terminalbench/` also has `lost_runs.py`, which says what the lost runs of that data set are. Two rules of the converters are decisions:

- **Second data set: a run with an empty patch has the score 0** (6,654 runs). The agent gave no patch, and the scoring program of the benchmark counts that as not resolved. A run with an error of the scoring program (125) or in no outcome list (9) is a lost run.
- **Third data set: a run with no reward is a lost run** (72 runs). No test gave a result for it. The mean in the result file of each job counts such a run as 0, so the pass rates of agentab are not the numbers of the leaderboard. The 72 are not all faults outside the agent: 38 of them have the exception type `AgentTimeoutError` (the agent reached its time limit), and for these the cause can be the agent. The other 34 have exception types that name the environment or the test step (26 are `DaytonaError`). 746 more runs have the same exception type and a reward, and they are runs with a score. `terminalbench/lost_runs_output.txt` has the counts. `lost_runs.py` was added after the review of the milestone. It changes no rule of the converter and no other output.

**The rule for the second and the third data set.** The rules of the converters, the pairs, the checks, and the limits were written, and the scripts were committed, before a script read a score of these data sets. The converters were tested on files made by hand. The selection of the data sets needed their structure, so scripts of the selection did open the result files before that. They counted the runs by type: for the second data set the runs with a test outcome, with an empty patch, with an error, and not complete. For the third data set the runs with and with no reward, and the types of exception. They counted no pass, and they calculated no pass rate. Then each `checks.sh` ran one time, and the first output is the recorded output. There is one exception. In the first run on the second data set, `invariant.py` stopped before it printed a line. In one comparison, the JSON output of agentab gave the upper end of an interval as `-0` (a number below 0 that is rounded to 6 decimal places), and a check of the script read that as "the interval holds 0, and agentab says `worse`". The check was corrected to accept an end that reads as 0. `swebench/invariant_output.txt` is from the second run. No limit, seed, pair, or number of comparisons changed.

## The results on the three data sets

| Check | Limit | First | Second | Third |
|---|---|---|---|---|
| The noise report: versions with all numbers the same as `second.py` | all | 17 of 17 | 12 of 12 | 7 of 7 |
| The comparison: pairs with the numbers, the verdict, and the cause the same as `second.py` | all | 65 of 65 | 66 of 66 | 21 of 21 |
| The same files on the two sides give `not known` with the cause `same_runs` | all | 17 of 17 | 12 of 12 | 7 of 7 |
| A version against itself: `better` or `worse` | 6.0% | 1.79% of 85,000 | 2.94% of 60,000 | 1.29% of 35,000 |
| A real pair with exchanged versions: `better` or `worse` | 6.0% | 2.36% of 325,000 | 3.90% of 330,000 | 2.48% of 105,000 |
| C1 on the shapes of the real pairs, versions exchanged: highest cell | 6.0% | 5.10% of 260 cells | 5.07% of 264 cells | 5.01% of 84 cells |
| C1 on the shapes of the real pairs, differences moved: highest cell | 6.0% | 5.13% | 4.33% | 4.35% |
| C2 on draws from the real pairs: highest cell | 6.0% | 4.86% of 195 cells | 5.30% of 198 cells | 4.79% of 63 cells |
| C5 on draws from the real pairs with 5 points or more: the change is found in | 70% or more | 81.87% to 87.18% (39 pairs) | 80.67% to 86.51% (48 pairs) | 82.94% to 86.80% (17 pairs) |

- The rates of the two checks of the invariant are for the verdict before the rule for lost runs, which is the larger count. With the rule, the final verdict is `better` or `worse` in 1.39% and 1.48% (first), 1.46% and 2.62% (second), and 0.21% and 0.57% (third).
- On the same comparisons, an interval with the normal multiplier 1.96 reports a difference in 5.35% and 5.27% (first), 5.09% and 5.08% (second), and 5.14% and 5.22% (third). So the two constructions are a fair case of "no difference on average", and agentab is more careful than the planned 5%.
- The cells of C1 use 20, 50, 100, and 400 tasks, and the cells of C2 use 50, 100, and 400 tasks, each with 10,000 comparisons. No cell needed the second run with 100,000 comparisons. With the differences moved, the scores are not 0 or 1 and the differences are not symmetric around 0. No real shape is near the known shape above the limit of [ADR 0019](../docs/adr/0019-the-cost-of-the-method-and-the-known-shape.md).
- In the first data set, the two versions with many lost runs (53 and 41) against themselves: `better` or `worse` in 1.16% and 2.66% before the rule for lost runs, and in 0.00% after it.

## Is the tool of use on real data

The pairs of each data set by the size of the measured difference, and how many of them get `better` or `worse` with no margin (`pairs_output.txt`, part 2):

| Measured difference | First: 97 tasks, 4 runs | Second: 500 tasks, 10 runs | Third: 89 tasks, 5 runs |
|---|---|---|---|
| below 5 points | 0 of 26 | 10 of 18 | 0 of 4 |
| 5 to 10 points | 5 of 18 | 6 of 6 | 0 of 4 |
| 10 points or more | 20 of 21 | 42 of 42 | 12 of 13 |
| `not different` with a margin of 5 points | 0 pairs | 10 pairs | 0 pairs |
| The smallest change that the data can show, for the pairs with `not known` | 9.8 to 16.5 points (median 13.2) | 2.3 to 4.5 points (median 2.6) | 9.2 to 14.6 points (median 12.9) |

- With about 90 tasks and 4 or 5 runs, agentab finds a difference of 10 points or more in 32 of 34 pairs, a difference of 5 to 10 points in 5 of 22 pairs, and no difference below 5 points. It can never say `not different` with a margin of 5 points.
- With 500 tasks and 10 runs, it gives a verdict for 58 of 66 pairs with no margin, and for 65 of 66 pairs with a margin of 5 points.
- The two pairs with 10 points or more and no verdict have `not known` with the cause `lost_runs`.
- These pairs are different models and scaffolds. The change that a team tests can be smaller. These data sets do not show how frequent each size is.

## Lost runs and absent tasks on real data

- **The rule for lost runs** ([ADR 0013](../docs/adr/0013-lost-runs-in-a-comparison.md)) changes a verdict of `better` or `worse` to `not known` in 5 of 12 pairs (first: 37 of the 65 pairs have a lost run in a shared task, and 12 of them have such a verdict before the rule), 2 of 60 (second: all 66 pairs have a lost run), and 4 of 16 (third: all 21 pairs have one). `pairs_output.txt`, part 3, lists these pairs with the two cases.
- **Tasks that only one version has** do not occur in the three data sets: 0 of 152 pairs. Each of the three runners writes a record for a run with no result. They occur when a converter leaves out the lost runs. Part 7 of `pairs_output.txt` does that for one version of each pair: in the first data set one version then loses 9 of its 97 tasks, and agentab does not use them, counts them, and gives its warning. In the second data set one version loses 1 of 500 tasks. agentab counts it and gives no warning, because the warning starts at 5% of the tasks.
- The noise report of the second data set shows that a temperature of 0 does not make the runs equal: for the 6 versions with a temperature of 0, two runs differ on 10.8% to 23.8% of the tasks (`swebench/noise_output.txt`, column `differ`).

## Two other tools on the reference pairs

`tau2/other_tools_output.txt` records the intervals of calibragate 0.5.0 and ARCI 3.14.0 for three pairs of the first data set, next to the interval of agentab on the same tasks. The repository has no script for this file: the two tools are third-party packages, and they ran in containers with no network, on 2026-12-29. A check on 2026-12-30: calibragate 0.5.0 was still the latest version, and the new version of ARCI, 3.15.0, gave the same output for the three pairs. `make validate` does not check it.

| Pair | agentab | calibragate, default | calibragate, `--estimand population` | ARCI `compare` |
|---|---|---|---|---|
| `claude-opus-4-8` to `claude-opus-5`, 97 tasks, +9.0 points | +0.2 to +17.2, `better` | +3.1 to +15.0, `PASS` | +1.0 to +17.0, `PASS` | -2.1 to +20.3, `cannot tell` |
| `claude-opus-4-7` to `claude-opus-4-8`, 97 tasks, -0.5 points | -6.0 to +5.0, `not known` | -6.4 to +5.4, `NOT_ENOUGH_EVIDENCE` | -6.4 to +5.4, `NOT_ENOUGH_EVIDENCE` | -6.4 to +5.5, `cannot tell` |
| `gpt-5-5` to `gpt-5-6-sol`, the 93 tasks with 2 runs or more with a score, +3.0 points | -3.4 to +9.1, `not known` | -3.7 to +9.6, `PASS` | -3.7 to +9.6, `PASS` | no range when it does not know the planned number of runs. With that number: -8.9 to +15.1, `cannot tell` |

The reasons for the differences:

- **The default of calibragate answers for these tasks only.** Only the noise between runs counts, and the selection of the tasks does not. Where the versions differ on single tasks (the first pair), its interval is narrower than the interval of agentab. It also adds variance for a task that always passes or always fails, so where the versions are near to each other, its interval is a little wider.
- **With `--estimand population`, calibragate answers the question of agentab.** On the first pair its interval is near the simple interval with the multiplier 1.96 (+1.1 to +16.9). The interval of agentab is wider, and its centre is nearer to 0, because of the tasks that it adds ([ADR 0011](../docs/adr/0011-the-interval-method.md)).
- **The range of ARCI** comes from a bound that makes no assumption about the distribution. It is 1.1 to 1.9 times as wide as the interval of agentab.
- **The verdicts are different questions.** `PASS` of calibragate says that the candidate is not worse by more than a tolerance of 5 points. `cannot tell` of ARCI is the `not known` of agentab.

## What the recorded outputs show

| Finding | Where |
|---|---|
| Two runs of the same version give a different result on 10% to 24% of the tasks. | Column `AA-diff` in `check_output.txt` |
| Two single runs of the same version differ by 3 points or more in 53% of the comparisons, and by 5 points or more in 26%. | `one_run_trap_output.txt` |
| A paired comparison with the task as the unit gives false alarms at the planned rate. A version against itself gives a false alarm in 5.2% of the comparisons (102 cells, 3.5% to 8.3%). | Section `False alarm check` in `check_output.txt` |
| The same tasks for the two versions need many fewer tasks than a split of the tasks between the versions. | Columns `tasks for 80% power` in `check_output.txt` |
| A method that counts each pair of runs as a unit looks correct when a version is compared with itself (4.5% to 5.7%). It reports a difference in 9% to 19% of the comparisons for three of four real pairs with exchanged versions, where the mean difference is 0. The method with the task as the unit stays at 4.6% to 6.5%. | `unit_check_output.txt` |

## Limits of this evidence

- The three data sets are benchmarks. In the first, the user in each conversation is simulated. None of them is production traffic.
- All three have scores of 0 and 1. No public data set was found that has scores between 0 and 1, repeated runs, and a license. The cells of `TestRealData` with the differences moved are the only real shapes with such scores.
- No data set has a control.
- `second.py` shares no code with agentab, but the same author wrote the two from the same decision records. It can share a wrong reading of a rule. It cannot share a slip in the code.
- A version against itself and a real pair with exchanged versions are symmetric around 0 by construction. The exact test keeps the rate in such a case for each interval method, when it is calculated. So these two checks test the code and the path of the real data more than the method. The cells with the differences moved, and the checks of C2 and C5, are the checks that can show a fault of the method on real shapes.
- The checks of C2 and C5, and the cells with 400 tasks, draw from one fixed set of 87 to 500 tasks again and again. They show what more tasks of the same kind give. They are not new tasks.
- The versions of the second data set come from one team, with one setup for the runs and for the scoring. The versions of the third ran at different times in three weeks.
- The versions of the first data set ran with three different commits of the benchmark code. The scripts compare only versions that ran with the same commit.
- Some versions ran three months apart. A change in the environment between the two dates is possible, and these data cannot show it.
- The false alarm table uses 600 comparisons for each cell. Thus each cell has an error of about 1 point, and single cells are above 6%.
- The columns for 50 to 1,600 tasks in `check_output.txt` draw from the same 97 tasks again and again. They show what more tasks of the same kind would give. They are not a measurement on 1,600 different tasks.
- The reference uses a simple interval (the normal multiplier 1.96). `unit_check_output.txt` shows that this is a little too narrow for about 100 tasks: some rows are above 6%. The interval of agentab is wider, and `compare_check_output.txt` shows its rates on the same comparisons.
- The comparisons of the invariant draw runs from one fixed set of 74 to 97 tasks. They are not a sample of new tasks, so no limit is set for one pair alone.

## Rules for this folder

- A script here must not import code from agentab. Its value is that it is independent.
- Data from the internet stay in a `data/` folder that git ignores. Read them with `python3 -I`.
- When a script changes, run it again and commit the new recorded output in the same commit.
- For a data set that the design did not see: write the rules of the converter, the pairs, the checks, and the limits, and commit the scripts, before a script reads a score. Test the converter on files made by hand. Then run one time, and record the first output with no change. A check that fails is a result. It does not change a limit ([ADR 0020](../docs/adr/0020-the-proof-on-real-data.md)).
- A converter writes a line for each run, also for a lost run.
