# How to use agentab

This page has each command and each option of agentab, the input formats, and what agentab does with the data. The [README](../README.md) has the short form. Read [`limits.md`](limits.md) before you use a verdict.

- [Install](#install)
- [Compare two versions](#compare-two-versions): [the verdicts](#the-verdicts-and-the-exit-codes), [the margin](#the-margin), [the control](#the-control), [the JSON output](#the-json-output), [a CI job](#in-a-ci-job)
- [See the noise of one version](#see-the-noise-of-one-version)
- [The input](#the-input)
- [What agentab does with the data](#what-agentab-does-with-the-data)
- [What agentab does not do](#what-agentab-does-not-do)

## Install

With Go 1.25 or later:

```sh
go install github.com/txabman42/agentab/cmd/agentab@latest
```

Without Go: each [release](https://github.com/txabman42/agentab/releases) has an archive for Linux and for macOS (amd64 and arm64) with the binary, and a file `checksums.txt` with the SHA-256 of each archive. The binaries have no signature of a developer. So macOS can refuse to start a binary that a browser downloaded. If it does, install with Go, or download the archive with `curl -LO`.

`agentab --version` prints the version, and `agentab help` prints the commands and the options. There is no binary for Windows, and agentab is not tested on Windows.

## Get the result files

agentab does not run your agent, and it does not score a run. Your eval does that, and agentab reads the result files. It needs three things from your eval ([the root problem](design.md#the-root-problem) says why):

- **The same tasks for the two versions.** Each task has an identifier that does not change. Use the same environment and the same scorer for the two versions.
- **A score for each run:** a `score` from 0 to 1, where a higher score is better.
- **Two executions of the eval or more for each version.** With one execution for each version, agentab cannot measure the noise, and the interval is wide.

### Try it with the example

[`examples/quickstart/`](../examples/quickstart/) has a small eval of a toy agent and its result files. The results are invented. In the folder of the repository:

```sh
agentab compare --baseline examples/quickstart/results/baseline/*.jsonl \
                --candidate examples/quickstart/results/candidate/*.jsonl
```

The eval makes the files again, in a folder that you name:

```sh
python3 examples/quickstart/eval.py FOLDER
```

### With Inspect AI

Run the eval one time for each version, with repeated runs and a JSON log:

```sh
inspect eval refund.py --model BASELINE_MODEL  --epochs 4 --log-format json --log-dir logs/baseline
inspect eval refund.py --model CANDIDATE_MODEL --epochs 4 --log-format json --log-dir logs/candidate
agentab compare --baseline logs/baseline/*.json --candidate logs/candidate/*.json
```

`--epochs` is the number of runs for each task. The two commands are the two versions: change the model, or the prompt and the tools of the eval, and keep the tasks and the scorer. You need no file of your own. We ran these options with Inspect AI 0.3.298. [The input](#the-input) has the rules for a log.

### With your own eval loop

Copy the loop of [`examples/quickstart/eval.py`](../examples/quickstart/eval.py), and replace its three marked parts: the tasks, the call of your agent, and your scorer. The loop does these things, which your code must also do if you write it again:

- It writes one file for each execution of the eval, in one folder for each version.
- It writes a line for each run. A wrong answer, or an agent that stops with no answer, is a run with the lowest score. Only a fault outside the agent (for example a timeout of an API) is a lost run, and it gets a line with `"lost": true`.
- It changes nothing but the version between the baseline and the candidate.

### With a different runner

Convert its results to the plain format: one line for each run. [The input](#the-input) has the rules. A reader for one more runner is possible: open an issue with a result file of the real runner.

## Compare two versions

1. Run your eval with the baseline and with the candidate on the same tasks ([get the result files](#get-the-result-files)). Run each version two times or more: with one run for each version the comparison is valid, but the interval is wide and agentab cannot measure the noise. agentab does not run the agent, and it does not score a run.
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

The [README](../README.md) shows the report of a real comparison.

### The verdicts and the exit codes

| Verdict | Exit code | Meaning |
|---|---|---|
| `better` | 0 | The candidate is better. The interval tells you by how much. |
| `worse` | 1 | The candidate is worse. |
| `not different` | 0 | Any difference is smaller than your margin. Possible only when you set a margin. |
| `not known` | 2 | The data cannot tell. agentab gives the cause, and what is missing. |

An error gives exit code 3 and no report.

### The margin

The margin (`--margin 3` is 3 points) is the smallest difference that is important to you. It is a number from 0.1 to 100, and there is no default. Without a margin, the verdict `not different` is not possible. With a margin, a `not known` because of too few data says how many tasks are necessary. This is the real output for a pair of versions with pass rates that are almost the same (the command line is shorter here):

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

### The control

The runs of the baseline are frequently older than the runs of the candidate, and the environment can change in that time: the model behind an API, a tool, the scoring. Run the baseline again together with the candidate, and give these new runs as the control (`--control FILE...`). The verdict then comes from the candidate against the control, and the output shows the drift between the old and the new runs of the baseline.

### The JSON output

`--format json` gives the same report as JSON for a program. For `not known`, the field `next` has the next step and the numbers. [ADR 0017](adr/0017-the-interface-of-the-compare-command.md) has all fields.

### In a CI job

The exit code is the answer. [`examples/ci/`](../examples/ci/) has a script that you can copy. It passes the job for `better` and `not different`, fails it for `worse`, and fails it with a request for more data for `not known`.

## See the noise of one version

Run your eval two times or more with the same version, and give agentab the result files of that version only. The report tells you if a difference that you saw can be noise, before you compare.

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

This is the real output for one version from the public results of a benchmark. The names of the files are shorter here. `--format json` gives this report as JSON for a program, and [ADR 0009](adr/0009-the-interface-of-the-noise-command.md) has the fields.

Limits of this report:

- It needs two runs or more for each task. With two runs, a task that changes its result in few runs can look stable.
- It gives the size of the noise only when 3 or more tasks have different results between their runs. With fewer, the data cannot show the size, and the report says so.
- "The smallest change" is the best case: a candidate that changes each task by the same amount. The real number is higher. A test checks that this number uses the same condition as the comparison, and no test in the repository checks it against the truth. The `compare` command gives the number for a real pair of versions, and that number has a test.
- The share "3 points or more" and the size of 95% of the differences are estimates from the runs in the files. They are too high on average when few tasks have noise ([ADR 0006](adr/0006-the-numbers-of-the-noise-report.md) has measured cases).
- It takes the scores as true, and it takes lost runs as lost by chance.

Other tools also report the noise between runs. This command is the first step to the comparison. It is not the part of agentab that is new.

## The input

agentab reads two formats, and it finds the format of each file from its content.

- **A plain file:** one JSON object for each run, one for each line, with a `task` and a `score` from 0 to 1. The optional fields are `run`, `agent`, and `version`. Write a line with `"lost": true` for a run that gave no result. If you leave the run out, agentab cannot see it. A field that is on a line two times is an error. agentab never changes a score: divide a score with a different range by its maximum before you write the file.
- **The JSON log of [Inspect AI](https://inspect.aisi.org.uk/).** Write the log as JSON with `inspect eval --log-format json`, or convert a log that you have with `inspect log convert --to json --output-dir DIR FILE`. agentab cannot read the default `.eval` file. The log must have one scorer. If an eval stopped and you ran it again with a retry, give only the log of the retry.

Each file is one execution of the eval, so four files give four runs for each task. One file with more than one run for each task is also accepted. [`design.md`](design.md) has all rules, and [ADR 0004](adr/0004-the-plain-format.md) has each field of a plain file.

## What agentab does with the data

- **The task is the unit.** agentab takes the mean score of the runs of each task for each version, then one difference for each task.
- **Tasks that only one version has are not used.** They are counted and shown.
- **`not known` by rule:** fewer than 10 tasks, no task with a difference between the two versions, or the same file (or the same run of a runner) for the two versions.
- **An exact test for few tasks.** When the interval does not hold 0, agentab also exchanges the two versions on each task in all possible ways and counts how frequently a difference of this size comes by chance. If that is more than 5%, the verdict is `not known`. An interval alone says `better` or `worse` too frequently when few tasks carry the difference.
- **Warnings:** the same `version` for the two sides, a different `agent`, a large difference in lost runs, tasks with different numbers of runs, and 5% or more of the tasks of one version that the other version does not have.

[`design.md`](design.md) describes the method, and [`evidence.md`](evidence.md) has the evidence for it.

## What agentab does not do

- It does not run your agent. Use your own runner, and give agentab the result files.
- It does not write tasks or score answers. Each run must already have a score.
- It does not split traffic, and it does not control a release.
- It does not store data, and it has no dashboard.

agentab reads files and gives a verdict. You decide what to do with the verdict.
