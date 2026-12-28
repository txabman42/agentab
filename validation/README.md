# Validation

This folder holds the evidence for the numbers in the documents. It also holds a second, independent implementation of the comparison, and the checks that compare agentab with it. The scripts use the words of the data source: a submission is a version, and a trial is a run.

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
| `to_plain.py` | Converts one result index to the plain format of agentab: one file for each trial number. With a list of tasks, it writes only these tasks. |
| `noise_check.sh`, `noise_check.py` | Run `agentab noise` on each version and compare the numbers with the recorded outputs. |
| `noise_check_output.txt` | The recorded output of `noise_check.py`. |
| `compare_check.sh`, `compare_check.py` | Run `agentab compare` on pairs of versions: against the second implementation, and where the mean difference is 0 by construction. |
| `compare_check_output.txt` | The recorded output of `compare_check.py`. |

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

## What the recorded outputs show

| Finding | Where |
|---|---|
| Two runs of the same version give a different result on 10% to 24% of the tasks. | Column `AA-diff` in `check_output.txt` |
| Two single runs of the same version differ by 3 points or more in 53% of the comparisons, and by 5 points or more in 26%. | `one_run_trap_output.txt` |
| A paired comparison with the task as the unit gives false alarms at the planned rate. A version against itself gives a false alarm in 5.2% of the comparisons (102 cells, 3.5% to 8.3%). | Section `False alarm check` in `check_output.txt` |
| The same tasks for the two versions need many fewer tasks than a split of the tasks between the versions. | Columns `tasks for 80% power` in `check_output.txt` |
| A method that counts each pair of runs as a unit looks correct when a version is compared with itself (about 5% to 6%). It reports a difference in 9% to 19% of the comparisons for three of four real pairs with exchanged versions, where the mean difference is 0. The method with the task as the unit stays at 4.6% to 6.5%. | `unit_check_output.txt` |

## Limits of this evidence

- It is one benchmark. The user in each conversation is simulated. It is not production traffic.
- The versions ran with three different commits of the benchmark code. The script compares only versions that ran with the same commit.
- Some versions ran three months apart. A change in the environment between the two dates is possible, and these data cannot show it.
- The false alarm table uses 600 comparisons for each cell. Thus each cell has an error of about 1 point, and single cells are above 6%.
- The columns for 50 to 1,600 tasks in `check_output.txt` draw from the same 97 tasks again and again. They show what more tasks of the same kind would give. They are not a measurement on 1,600 different tasks.
- The reference uses a simple interval (the normal multiplier 1.96). `unit_check_output.txt` shows that this is a little too narrow for about 100 tasks: some rows are above 6%. The interval of agentab is wider, and `compare_check_output.txt` shows its rates on the same comparisons.
- The comparisons of the invariant draw runs from one fixed set of 74 to 97 tasks. They are not a sample of new tasks, so no limit is set for one pair alone.

## Rules for this folder

- A script here must not import code from agentab. Its value is that it is independent.
- Data from the internet stay in a `data/` folder that git ignores. Read them with `python3 -I`.
- When a script changes, run it again and commit the new recorded output in the same commit.
