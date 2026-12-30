# ADR 0020: The proof on real data: all versions, three data sets, one command

Status: accepted (2026-12-29)

## Context

Layer 3 of [`docs/testing.md`](../testing.md) tests the claims on public results from real agents. Before this record, these checks used 4 versions and 5 pairs of one data set, and the method was developed with that data set. The document said that the same checks run on a second public data set before the first release.

Four things were open:

1. Which data. A data set that the design did not see must have repeated runs for each task, the same tasks for each version, a score from a check and not from a person, and a license that permits the use.
2. Which checks. The checks of the first data set compared two numbers for 5 pairs. They did not compare the interval, the verdict, or the cause, and they did not use the runs that are lost.
3. How to keep the evidence honest. The person who writes a check can see its result and change the check until it passes.
4. How a reader runs all of it.

## Decision

### Three data sets

| | Data set | Versions, tasks, runs | Source and license |
|---|---|---|---|
| First | tau2-bench, the domain `banking_knowledge`. The method was developed with it | 17, 97, 4 | The public results of the benchmark. The checks compare only versions that ran with the same commit of the benchmark: 65 pairs |
| Second | SWE-bench Verified, the results of the paper "On Randomness in Agentic Evals" (Bjarnason, Silva, Monperrus, 2026, arXiv 2602.07150): 2 scaffolds, 3 models, 2 temperatures | 12, 500, 10 | The Hugging Face dataset `ASSERT-KTH/agentic-evals-artifacts` at a fixed revision, CC BY 4.0. 66 pairs |
| Third | Terminal-Bench 2.0, the 7 submissions of the agent Terminus 2 to the leaderboard | 7, 89, 5 | The Hugging Face dataset `harborframework/terminal-bench-2-leaderboard` at a fixed revision, Apache-2.0. 21 pairs |

- The second data set is the data set of layer 3 that the design did not see. It is a different benchmark, a different kind of task, and a different team.
- The third data set was not necessary for layer 3. It has the size of the eval of a normal team, and it has lost runs that its runner marks. The second data set is much larger than that.
- The data are not in the repository. A script downloads the result files, which are small (about 9 MB for the three data sets).

### The conversion to the plain format

Each data set has a script `to_plain.py` with its rules in the header. Two rules are decisions:

- **Second data set: a run with an empty patch has the score 0.** The agent gave no patch. That is a result of the agent, and the scoring program of the benchmark counts it as not resolved. A run with an error of the scoring program, or a run that is in no outcome list, is a lost run.
- **Third data set: a run with no reward is a lost run.** No test gave a result for it. The mean in the result file of each job counts such a run as 0. agentab does not ([ADR 0002](0002-a-lost-run-is-not-a-score.md)). The review of the milestone found what these runs are (R4-08): 38 of the 72 have the exception type `AgentTimeoutError`, so the cause can be the agent and not a fault outside it. The rule did not change, because it was written before the first run. `validation/terminalbench/lost_runs_output.txt` has the counts.

A converter writes a line for each run, also for a lost run. A converter that leaves out the lost runs makes tasks that only one version has.

### The checks

The scripts of `validation/checks/` take a data set in the plain format, and a file that says which versions ran in the same conditions. They are the same for each data set.

| Check | Limit |
|---|---|
| The noise report of each version against `second.py` | Each number to 0.000002, the counts the same |
| The comparison of each pair against `second.py`, with no margin and with a margin of 5 points | The difference, the standard error, the interval, and the two cases of the lost runs to 0.000002. The tasks, the verdict, and the cause the same |
| The same files on the two sides, each version | `not known` with the cause `same_runs` |
| A version with no line for its lost runs | The same numbers as `second.py`, and the tasks that are then absent are counted |
| A version against itself, each version, 5,000 comparisons, through the command | Over all comparisons, `better` plus `worse` in not more than 6.0% |
| A real pair with exchanged versions, each pair, 5,000 comparisons, through the command | The same |
| C1 on the shapes of the real pairs (`TestRealData`): each pair, 20, 50, 100, and 400 tasks, two ways | 6.0% in each cell, with the rule of the grid for a second run (100,000 comparisons, 5.5%) |
| C2 on draws from the real pairs (`TestRealData`): 50, 100, and 400 tasks | The interval does not hold the true difference in not more than 6.0%, with the same rule |
| C5 on draws from the real pairs (`TestRealData`): each pair with a difference of 5 points or more | With the number of tasks that agentab gives, the change is found in 70% or more |

- **`second.py` is a second implementation** of the comparison and of the noise report, in Python, with no code of agentab: the interval, the exact test with whole numbers, the verdict rule, the rule for lost runs, and the noise numbers. The first reference (`validation/tau2/check.py`) stays, with its own checks.
- **The checks give agentab the data as a user gives them:** all tasks, all runs, and a lost run as a lost run.
- **The limit of 6.0% is for the count before the rule for lost runs.** With lost runs, the rule changes most verdicts to `not known`, so the final count is lower and cannot show an error of the interval.
- **The two ways of C1.** `exchanged`: draw tasks with their real runs, and exchange the two versions on each task with probability 1/2. `moved`: each task has one run for each version, and its difference `d` becomes `(d - mean) / (1 + |mean|)`. The mean difference is then 0, and the differences are not symmetric around 0. This way has scores that are not 0 or 1.
- **C2 and C5** draw tasks with replacement from one real pair. The true difference is the mean difference of the pair.
- The line of the gate "is the tool of use" (half or more of the pairs with a measured difference of 10 points or more get `better` or `worse`) was a stop rule of the milestone that made these checks. The table is a part of the recorded output. It is not a test.

### A Go test reads the real shapes

`TestRealData` is in `internal/compare/`. It reads the file that the environment variable `AGENTAB_REAL` names, and it does nothing when the variable is not set. So `make check` and `make prove` do not run it.

- It is Go test code and not a script, because it makes about 3 to 8 million comparisons for a data set. Through the command that takes hours. In the test it takes 1 to 3 minutes.
- It calls the function that the command calls (`compare.New`), with the limits of the grid (`limitAlarm`, `limitAlarmRe`, `rerunComparisons`).
- It has its own seed constant. The seed of a cell is the constant and the position of the cell, as in the grid.
- `validation/` has no Go code. A Python script there writes the file that the test reads.

### The rule for a data set that the design did not see

1. Write the rules of the conversion, the pairs, the checks, the limits, and what counts as a failure. Commit the scripts. Test a converter only on files that are made by hand.
2. Run the checks one time. Record the first output with no change.
3. A check that fails is a result. Do not change the method, a limit, a seed, the pairs, or the set of tasks after the first output. Report the failure and examine its cause in a separate step.
4. A defect of a script (it cannot read a file, or it stops) can be corrected. The documents then say what changed and why.

The order of the commits shows steps 1 and 2 for a reader: the commit of the scripts is before the commit of each recorded output.

### One command

`make validate` runs `validation/validate.sh`: the three scripts of the first reference, and `checks.sh` of each data set. Each script compares its outputs with the recorded outputs. The command fails when an output is different. It also fails when a check of `validation/checks/`, or `compare_check.py` of the first reference, gives an exit code that is not 0. The exit code of `noise_check.py` is not used: it is 1 today, because 3 versions are outside its limit against the reference script, and the recorded output has the reason. It is not a part of `make check`, because it needs the network for the first run and it takes about 45 minutes.

## Consequences

- The claims of layer 3 have evidence from three data sets, and each number of the documents about real data comes from a recorded output.
- A fourth data set needs a folder with `fetch.sh`, `to_plain.py`, and `checks.sh`, and the rule above.
- The repository gets 18 recorded files more: 15 outputs of the checks, one with the types of the lost runs of the third data set, and two that no script of the repository makes (the lines of two other tools, and the tests that fail with each change of the statistics). A change of the statistics changes many of them, and the commit must say why.

## Limits

- **All three data sets have scores of 0 and 1.** No public data set with a license was found that has a score between 0 and 1 and repeated runs. The `moved` cells are the only real shapes with such scores.
- **A version against itself and a real pair with exchanged versions are symmetric by construction.** When the exact test is calculated, it keeps the rate in these two checks for each method of the interval. They test the code and the path of the real data. C1 with the way `moved`, C2, and C5 are the checks that can show a fault of the method on real shapes.
- **The draws come from one fixed set of tasks.** They show what more tasks of the same kind give. They are not new tasks.
- **The second data set comes from one team, with one setup for the runs and for the scoring.** The versions of the third data set ran at different times in three weeks. agentab cannot see a change of the environment.
- **The first output cannot be proved from the repository alone.** The commit times support it. The person who ran the checks could have run them before.
- **The selection saw the structure of the two data sets.** To select them, scripts opened the result files before the rules were written. They counted the runs by type: for the second data set the runs with a test outcome, with an empty patch, with an error, and not complete. For the third data set the runs with and with no reward, and the types of exception. They counted no pass and calculated no pass rate. So the rules were written before a script read a score, and not before a script read a file. The rule "a run with no reward is a lost run" was written when the number of these runs and their types of exception were known.

## Evidence

The recorded outputs of each data set (`noise_output.txt`, `pairs_output.txt`, `invariant_output.txt`, `cells_output.txt`):

| | First | Second | Third |
|---|---|---|---|
| Versions the same as `second.py` (noise report) | 17 of 17 | 12 of 12 | 7 of 7 |
| Pairs the same as `second.py` | 65 of 65 | 66 of 66 | 21 of 21 |
| A version against itself, `better` or `worse` | 1.79% of 85,000 | 2.94% of 60,000 | 1.29% of 35,000 |
| A real pair with exchanged versions | 2.36% of 325,000 | 3.90% of 330,000 | 2.48% of 105,000 |
| C1, `exchanged`, highest cell | 5.10% | 5.07% | 5.01% |
| C1, `moved`, highest cell | 5.13% | 4.33% | 4.35% |
| C2, highest cell | 4.86% | 5.30% | 4.79% |
| C5, the change is found in | 81.87% to 87.18% | 80.67% to 86.51% | 82.94% to 86.80% |
| Pairs with 10 points or more that get `better` or `worse` | 20 of 21 | 42 of 42 | 12 of 13 |

No cell needed the second run. The output of the second data set is the first output, with one exception: `invariant.py` stopped in its first run on a defect of the script, before it printed a line. An end of an interval that the JSON output gives as `-0` was read as "the interval holds 0". The script was corrected, and its recorded output is from the second run. [`validation/README.md`](../../validation/README.md) has the details.
