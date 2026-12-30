# agentab

agentab compares two versions of an AI agent on the same tasks: the version that you have now (the **baseline**) and the new version (the **candidate**). It tells you if the candidate is better, worse, or not different, by how much, and how sure it is.

An agent does not give the same result each time. agentab separates a real change from this noise. It says `not known` when the data are not sufficient.

<!-- recorded output: compare -->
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

This is the real output for two versions of an agent in the public results of a benchmark. The names of the folders are shorter here. [Reproduce the numbers](#reproduce-the-numbers) shows how to get the files.

| Verdict | Exit code | Meaning |
|---|---|---|
| `better` | 0 | The candidate is better. The interval tells you by how much. |
| `worse` | 1 | The candidate is worse. |
| `not different` | 0 | Any difference is smaller than your margin. Possible only when you set a margin. |
| `not known` | 2 | The data cannot tell. agentab gives the cause, and what is missing. |

An error gives exit code 3 and no report.

> **Status: an early release.** The method is tested on simulated data and on the public results of three benchmarks. agentab is more careful than its planned rate of false alarms, and one known shape of data is above that rate. Read the [limits](#limits) before you use a verdict. The text output and the JSON fields can change before version 1.0.

## Why you need it

Run the same version of an agent on the same tasks two times, and the scores are different. We measured this on public results of three benchmarks, with 36 agent versions:

| What we measured | Result |
|---|---|
| Tasks where two runs of the **same** version give a different result | 10% to 24% |
| Two single runs of the **same** version on about 90 tasks: the pass rates differ by 3 points or more | in 42% to 60% of the comparisons |

So when you change a model, a prompt, or a tool and the score moves by 3 points, you cannot tell if your change did that. With about 90 tasks, one run against one run shows a difference of that size in about half of the cases, with no change at all.

## Install

With Go 1.25 or later:

```sh
go install github.com/txabman42/agentab/cmd/agentab@latest
```

Without Go: each [release](https://github.com/txabman42/agentab/releases) has an archive for Linux and for macOS (amd64 and arm64) with the binary, and a file `checksums.txt` with the SHA-256 of each archive. The binaries have no signature of a developer. So macOS can refuse to start a binary that a browser downloaded. If it does, install with Go, or download the archive with `curl -LO`.

`agentab --version` prints the version. There is no binary for Windows, and agentab is not tested on Windows.

## Run

1. Run your eval with the baseline and with the candidate on the same tasks. Run each version two times or more: with one run for each version the comparison is valid, but the interval is wide and agentab cannot measure the noise. agentab does not run the agent, and it does not score a run.
2. Write the results as files, one file for each execution of the eval. A file has one JSON object for each run, one for each line:

   ```json
   {"task": "refund-017", "score": 1}
   {"task": "refund-018", "score": 0}
   {"task": "refund-019", "lost": true}
   ```

   agentab also reads the JSON log of Inspect AI. [The input](#the-input) has the rules.
3. Compare:

   ```sh
   agentab compare --baseline base/*.jsonl --candidate cand/*.jsonl --margin 3
   ```

**The margin** (`--margin 3` is 3 points) is the smallest difference that is important to you. It is a number from 0.1 to 100, and there is no default. Without a margin, the verdict `not different` is not possible. With a margin, a `not known` because of too few data says how many tasks are necessary. This is the real output for a second pair of versions, with pass rates that are almost the same:

<!-- recorded output: compare with a margin -->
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
  ...
```

**The control** (`--control FILE...`). The runs of the baseline are frequently older than the runs of the candidate, and the environment can change in that time: the model behind an API, a tool, the scoring. Run the baseline again together with the candidate, and give these new runs as the control. The verdict then comes from the candidate against the control, and the output shows the drift between the old and the new runs of the baseline.

**`--format json`** gives the same report as JSON for a program. For `not known`, the field `next` has the next step and the numbers. [ADR 0017](docs/adr/0017-the-interface-of-the-compare-command.md) has all fields.

**In a CI job,** the exit code is the answer. [`examples/ci/`](examples/ci/) has a script that you can copy. It passes the job for `better` and `not different`, fails it for `worse`, and fails it with a request for more data for `not known`.

## Limits

- **The verdict is for the kind of work that the tasks are a sample of.** If your tasks are not like the real use of the agent, the verdict does not extend to the real use.
- **agentab is more careful than the planned 5% of false alarms, and that has a cost.** When there is no difference on average, it says `better` or `worse` in 1.3% to 3.9% of the comparisons on public results (the limit of the tests is 6.0%). So it finds a true difference less frequently than a simple interval. In the simulation with a true difference of 10 points, it says `better` or `worse` in 73.1% of the comparisons with 100 tasks, in 33.0% with 50 tasks, and in 2.5% with 20 tasks.
- **Small changes need many tasks.** In public results, for the pairs of versions with the verdict `not known`, the smallest change that the data can show is 9.8 to 16.5 points in a data set with 97 tasks and 4 runs for each task (40 of 65 pairs), and 2.3 to 4.5 points in a data set with 500 tasks and 10 runs for each task (8 of 66 pairs). Most of the pairs have lost runs, so a pair can use fewer tasks or fewer runs than its data set has. The numbers depend on the pair of versions. A smaller change gives `not known` in most comparisons. [What real results show](#what-real-results-show) has the numbers.
- **One known shape of data is above the planned rate.** The scores are between 0 and 1 with almost no noise, a third to a half of the tasks go from 1 to 0, and all other tasks get better by the amount that keeps the mean the same. An exact calculation for each number of tasks from 10 to 110 gives a rate of `better` or `worse` above 6.0% for 32 of these 101 numbers of tasks. The highest rate is 7.08%. The 14 shapes of this type in the simulation give 5.73% to 7.61%, and the limit of the tests for this shape is 8.0%. The same occurs with scores of pass and fail when each task has very many runs. A review found this shape, and the method did not change for it ([ADR 0019](docs/adr/0019-the-cost-of-the-method-and-the-known-shape.md)).
- **"The smallest change" and the number of tasks are careful.** agentab calculates them for the case where few tasks carry all the change. For a change that is spread over the tasks, the numbers are larger than necessary. agentab gives no number of runs: more runs make only the noise smaller ([ADR 0022](docs/adr/0022-the-number-of-runs-goes-out-of-compare.md)).
- **It cannot see a change of the environment** unless you give a control.
- **Many comparisons add false alarms.** If you compare many candidates and keep the best one, or you look many times and stop when the result is good, the rate of false alarms is higher than the planned rate. agentab has no protection against this. Run the winner again against the baseline, with new runs.
- **A lost run is counted in the worst case.** A run is lost when it has no score because of a fault outside the agent. The output shows the difference with each lost run counted against the candidate, and for the candidate. If the verdict is not the same in these two cases, the verdict is `not known`. With many lost runs, that is the usual verdict.
- **It takes the scores as true.** If a judge model gave the scores, its errors are not in the interval.
- **The evidence from real results is for scores of pass and fail.** agentab was developed with one public data set and checked on two more. No public data set was found that has scores between 0 and 1, repeated runs, and a license. For such scores the evidence is the simulation.
- **An exit code alone can be wrong after a fault of the program.** A fault that the Go runtime cannot catch (for example, no memory left) ends the program with exit code 2 and no report, and 2 is also the code of `not known`. A program that must be sure reads the verdict of the report also ([ADR 0023](docs/adr/0023-an-error-of-the-program.md)). The script in [`examples/ci/`](examples/ci/) does this.
- **It does not compare cost or duration.** It compares the score only.

## See the noise of one version

Run your eval two times or more with the same version, and give agentab the result files. The report tells you if a difference that you saw can be noise, before you compare.

<!-- recorded output: noise -->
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

This is the real output for one version from the public results. Limits of this report:

- It needs two runs or more for each task. With two runs, a task that changes its result in few runs can look stable.
- It gives the size of the noise only when 3 or more tasks have different results between their runs. With fewer, the data cannot show the size, and the report says so.
- "The smallest change" is the best case: a candidate that changes each task by the same amount. The real number is higher. A test checks that this number uses the same condition as the comparison, and no test in the repository checks it against the truth. The `compare` command gives the number for a real pair of versions, and that number has a test.
- The share "3 points or more" and the size of 95% of the differences are estimates from the runs in the files. They are too high on average when few tasks have noise ([ADR 0006](docs/adr/0006-the-numbers-of-the-noise-report.md) has measured cases).
- It takes the scores as true, and it takes lost runs as lost by chance.

Other tools also report the noise between runs. This command is the first step to the comparison. It is not the part of agentab that is new.

## The input

agentab reads two formats, and it finds the format of each file from its content.

- **A plain file:** one JSON object for each run, one for each line, with a `task` and a `score` from 0 to 1. The optional fields are `run`, `agent`, and `version`. Write a line with `"lost": true` for a run that gave no result. If you leave the run out, agentab cannot see it. A field that is on a line two times is an error. agentab never changes a score: divide a score with a different range by its maximum before you write the file.
- **The JSON log of [Inspect AI](https://inspect.aisi.org.uk/).** Write the log as JSON with `inspect eval --log-format json`, or convert a log that you have with `inspect log convert --to json --output-dir DIR FILE`. agentab cannot read the default `.eval` file. The log must have one scorer. If an eval stopped and you ran it again with a retry, give only the log of the retry.

Each file is one execution of the eval, so four files give four runs for each task. One file with more than one run for each task is also accepted. [`docs/design.md`](docs/design.md) has all rules.

### What agentab does with the data

- **The task is the unit.** agentab takes the mean score of the runs of each task for each version, then one difference for each task.
- **Tasks that only one version has are not used.** They are counted and shown.
- **`not known` by rule:** fewer than 10 tasks, no task with a difference between the two versions, or the same file (or the same run of a runner) for the two versions.
- **An exact test for few tasks.** When the interval does not hold 0, agentab also exchanges the two versions on each task in all possible ways and counts how frequently a difference of this size comes by chance. If that is more than 5%, the verdict is `not known`. An interval alone says `better` or `worse` too frequently when few tasks carry the difference.
- **Warnings:** the same `version` for the two sides, a different `agent`, a large difference in lost runs, tasks with different numbers of runs, and 5% or more of the tasks of one version that the other version does not have.

## What agentab does not do

- It does not run your agent. Use your own runner (your eval tool), and give agentab the result files.
- It does not write tasks or score answers. Each run must already have a score.
- It does not split traffic, and it does not control a release.
- It does not store data, and it has no dashboard.

agentab reads files and gives a verdict. You decide what to do with the verdict.

## Why you can trust a verdict

A tool that gives verdicts must prove them.

- **Each claim has a test before it is on this page as a fact.** The main claim: when the candidate is not better and not worse on average, agentab says `better` or `worse` in not more than the planned rate. A simulation with 2,280 shapes of data tests it (`make prove`). In each shape with no difference on average, the rate is not more than 4.93%. The exception is the known shape in the [limits](#limits).
- **The same test on real results.** Three public data sets, with 36 agent versions and 152 pairs of versions. The design did not see two of the data sets: their checks and limits were written before a script read a score ([`validation/README.md`](validation/README.md) states one exception).
- **The task is the unit.** Ten runs of one task do not count as ten tasks. In the public results, a method that counts each pair of runs as a unit reports a difference in up to 18.9% of the comparisons where there is none on average.
- **A second implementation checks the numbers.** A Python script in [`validation/`](validation/), with no shared code, has the full method. For each of the 152 pairs, agentab gives the same difference, the same interval, the same verdict, and the same cause.
- **Independent reviews look for wrong verdicts.** A reviewer who did not write the code looks for data that give a confident wrong verdict. The reviews found shapes of data that the simulation did not have. The method changed for most of them, and one is the known shape in the [limits](#limits). [`docs/testing.md`](docs/testing.md) has what each review found.
- **This page is tested.** Each output on this page is a recorded output of the binary, and each number has a recorded output as its source. A test fails when the page and a recorded output do not agree (`readme_test.go`).
- **What is not proved:** the planned rate in the known shape. No real data with scores between 0 and 1, and no real data with a control, were tested. The simulation has the shapes that people thought of, and a next review can find more.

### What real results show

The pairs of versions of the three public data sets, by the size of the measured difference, and how many of them get `better` or `worse`:

| Measured difference | 97 tasks, 4 runs (65 pairs) | 89 tasks, 5 runs (21 pairs) | 500 tasks, 10 runs (66 pairs) |
|---|---|---|---|
| below 5 points | 0 of 26 | 0 of 4 | 10 of 18 |
| 5 to 10 points | 5 of 18 | 0 of 4 | 6 of 6 |
| 10 points or more | 20 of 21 | 12 of 13 | 42 of 42 |

With about 90 tasks and 4 or 5 runs, agentab found a difference of 10 points or more for almost all of these pairs, and a difference below 5 points for none of them. These pairs are different models and scaffolds. The change that you test can be smaller. Use `agentab noise` to see what your tasks can show.

## Reproduce the numbers

The numbers on this page come from the recorded outputs in [`validation/`](validation/). The scripts need Go, Python 3, and `curl`, and no other package. [`validation/README.md`](validation/README.md) explains the data and each output.

```sh
make build
sh validation/tau2/readme.sh    # the three commands of this page, on the public results (the first run downloads them)
make prove                      # the simulation, about 5 minutes
make validate                   # all checks on the three public data sets, about 45 minutes
```

After `sh validation/tau2/readme.sh`, the folder `validation/tau2/out/readme/` has the plain files of three versions, and the first command of this page is:

```sh
cd validation/tau2/out/readme
./agentab compare --baseline claude-opus-4-8_sierra_2026-08-04/run*.jsonl \
                  --candidate claude-opus-5_sierra_2026-08-04/run*.jsonl
```

## Contribute

[`CONTRIBUTING.md`](CONTRIBUTING.md) says how to build, test, and propose a change. A report of a wrong verdict is the most valuable report: the issue form asks for the data, or for a script that makes data of the same shape. [`SECURITY.md`](SECURITY.md) says how to report a security problem. [`CHANGELOG.md`](CHANGELOG.md) has the changes of each version.

## The method and its sources

The interval of the difference starts from the method of Bonett and Price for paired data, in the form for repeated runs of the Python package evalstats, with the task as the unit. agentab gives more weight to what a sample cannot show, and an exact test must confirm an interval that does not hold 0. [`docs/references.md`](docs/references.md) has the references of the method and of the public data sets. [`docs/design.md`](docs/design.md) describes the method and its limits, and [`docs/adr/`](docs/adr/) has each decision.

## License

[Apache License 2.0](LICENSE)
