# agentab

[![CI](https://github.com/txabman42/agentab/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/txabman42/agentab/actions/workflows/ci.yml)
[![Go version](https://img.shields.io/github/go-mod/go-version/txabman42/agentab)](go.mod)
[![Release](https://img.shields.io/github/v/release/txabman42/agentab)](https://github.com/txabman42/agentab/releases)
[![License](https://img.shields.io/github/license/txabman42/agentab)](LICENSE)

**Is the new version of your AI agent better, or is the difference only noise?**

agentab is a command-line tool. You give it the result files of your eval for two versions of an agent: the version that you have now (the **baseline**) and the new version (the **candidate**). It gives you a verdict: `better`, `worse`, `not different`, or `not known`. It tells you by how much, and how sure it is.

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

This is the real output for two versions of an agent in the public results of a benchmark. The names of the folders are shorter here. [`docs/evidence.md`](docs/evidence.md#reproduce-the-numbers) shows how to get the files.

> **Status: an early release.** Read the [limits](#limits) before you use a verdict. The text output and the JSON fields can change before version 1.0.

## Why you need it

The score of an agent changes from run to run, also when you change nothing. We measured this on the public results of three benchmarks, with 36 agent versions:

| What we measured | Result |
|---|---|
| Tasks where two runs of the **same** version give a different result | 10% to 24% |
| Two single runs of the **same** version on about 90 tasks: the pass rates differ by 3 points or more | in 42% to 60% of the comparisons |

So when you change a model, a prompt, or a tool and the score moves by 3 points, you cannot tell if your change did that.

agentab separates a real change from this noise. When the data are not sufficient, it says `not known`.

## When to use it

Use agentab when you have an eval (a set of tasks, and a score for each run) and you changed something in your agent: the model, a prompt, a tool, or the code.

| Your question | What you run |
|---|---|
| Is the candidate better or worse than the baseline? | `agentab compare` (see the [quick start](#quick-start)) |
| Is the difference too small to be important? | `agentab compare --margin POINTS` ([the margin](docs/guide.md#the-margin)) |
| Can a CI job decide from the verdict? | The script in [`examples/ci/`](examples/ci/). By default, `worse` and `not known` fail the job. |
| How much noise does my eval have? | `agentab noise` ([the noise of one version](docs/guide.md#see-the-noise-of-one-version)) |
| The runs of my baseline are old. Can I still compare? | `--control` with new runs of the baseline ([the control](docs/guide.md#the-control)) |

Do not use it for these:

- **To run your agent, or to score answers.** Your eval does that, and agentab reads its result files.
- **To compare cost or duration.** agentab compares the score only.
- **For live traffic that is split between two versions.** agentab needs the same tasks for the two versions.
- **With very few tasks.** With fewer than 10 tasks the verdict is always `not known`.

## Why you can trust it

A comparison of two pass rates does not tell you how frequently it is wrong. agentab does, and you can check it.

A **false alarm** is a reported difference when there is no difference on average. It makes you ship a change that did nothing, or stop one that did no harm. agentab is made to give a false alarm in not more than 5% of the comparisons (the planned rate).

We tested three methods on eight cases from the public results of one benchmark, where the mean difference is 0 by construction (versions against themselves, and real pairs with the two versions exchanged at random on each task). Each method did 5,000 comparisons of each case. The table has the lowest and the highest rate of the eight cases.

| The method | False alarms |
|---|---|
| Each pair of runs counts as a new task | in 4.5% to 18.9% of the comparisons |
| One difference for each task, with a simple interval | in 4.3% to 6.5% of the comparisons |
| agentab | in 0.6% to 3.4% of the comparisons |

Only agentab is below the planned rate in each case. The cost: with few tasks you get `not known` frequently (see the [limits](#limits)). These cases are small, and they are an easy kind of case for agentab. So the evidence has larger data and harder shapes:

- **A simulation with 2,280 shapes of data.** More than half of the shapes have no difference on average. One known shape is above the planned rate (see the [limits](#limits)).
- **The public results of three benchmarks,** with 36 agent versions and 152 pairs of versions. agentab gives a false alarm in 1.3% to 3.9% of the comparisons on public results (the limit of the tests is 6.0%). The highest rate for one pair is 5.3%, with 500 tasks.
- **A second implementation** in Python, with no shared code, gives the same numbers and the same verdict for each pair.
- **Independent reviews** look for data that give a confident wrong verdict.
- **A test** compares each output and each number on this page with its source.

[`docs/evidence.md`](docs/evidence.md) has the details, and the commands that make each number again. We did not measure the false alarms of other tools: [`validation/README.md`](validation/README.md#two-other-tools-on-the-reference-pairs) puts the intervals of two of them next to agentab on three real pairs.

## Install

With Go 1.25 or later:

```sh
go install github.com/txabman42/agentab/cmd/agentab@latest
```

Without Go: each [release](https://github.com/txabman42/agentab/releases) has a binary for Linux and for macOS (amd64 and arm64). The binaries have no signature of a developer, so macOS can refuse to start one: the [install notes](docs/guide.md#install) say what to do. There is no binary for Windows, and agentab is not tested on Windows.

## Quick start

**Try it first.** The repository has the result files of a small example eval. Its agent is a toy, and its results are invented:

```sh
git clone https://github.com/txabman42/agentab
cd agentab
agentab compare --baseline examples/quickstart/results/baseline/*.jsonl \
                --candidate examples/quickstart/results/candidate/*.jsonl
```

**Then use your own eval:**

1. Run your eval with the baseline and with the candidate on the same tasks, two times or more for each version.
2. Get one result file for each execution of the eval:

   | You have | Do this |
   |---|---|
   | [Inspect AI](https://inspect.aisi.org.uk/) | Add `--epochs` and `--log-format json` to `inspect eval`. agentab reads the logs. |
   | Your own eval loop | Copy the loop of [`examples/quickstart/eval.py`](examples/quickstart/eval.py). It writes the files. |
   | A different runner | Convert its results to the plain format below. |

   The plain format has one line for each run (one task, done one time): a JSON object with a `task` and a `score` from 0 to 1, or with `"lost": true` for a run that gave no result.

   ```json
   {"task": "refund-017", "score": 1}
   {"task": "refund-018", "score": 0}
   {"task": "refund-019", "lost": true}
   ```

3. Compare:

   ```sh
   agentab compare --baseline base/*.jsonl --candidate cand/*.jsonl
   ```

[Get the result files](docs/guide.md#get-the-result-files) has the commands of each way.

Each verdict has an exit code, so a script or a CI job can use it. `--format json` gives the report as JSON.

| Verdict | Exit code | Meaning |
|---|---|---|
| `better` | 0 | The candidate is better. The interval tells you by how much. |
| `worse` | 1 | The candidate is worse. |
| `not different` | 0 | Any difference is smaller than your margin. Possible only when you set a margin. |
| `not known` | 2 | The data cannot tell. agentab gives the cause, and what is missing. |

An error gives exit code 3 and no report.

## Limits

[`docs/limits.md`](docs/limits.md) has all limits, with their numbers.

- **The verdict is for the kind of work that your tasks are a sample of.** It does not extend to work that your tasks are not like.
- **With few tasks you get `not known` frequently.** In the simulation with a true difference of 10 points, it says `better` or `worse` in 73.1% of the comparisons with 100 tasks, in 33.0% with 50 tasks, and in 2.5% with 20 tasks.
- **One known shape of data is above the planned rate of false alarms.** [`docs/limits.md`](docs/limits.md#where-the-rate-of-false-alarms-is-higher) describes the shape and gives its rates.
- **It takes the scores as true,** and it cannot see a change of the environment unless you give a control.
- **Many comparisons add false alarms.** If you compare many candidates and keep the best one, run the winner again against the baseline, with new runs.
- **The evidence from real results is for scores of pass and fail.** For other scores the evidence is the simulation.

## Questions

### What do I do with `not known`?

Read the lines `cause` and `missing` of the report. They say why the data cannot tell, and what is missing: for example more tasks, a margin, or new runs for the lost runs. `not known` is not an error, and it does not mean that the candidate is as good as the baseline.

### How many tasks and runs do I need?

Run each version two times or more. Then `agentab noise` with the files of the baseline tells you the smallest change that a comparison on your tasks could show, in the best case. With a margin, a `not known` because of too few data says how many tasks are necessary.

## Documentation

| Page | What it has |
|---|---|
| [`docs/guide.md`](docs/guide.md) | Each command and option, the input formats, and what agentab does with the data |
| [`docs/limits.md`](docs/limits.md) | All limits, with their numbers |
| [`docs/evidence.md`](docs/evidence.md) | The evidence, the results on public data, and how to make each number again |
| [`docs/design.md`](docs/design.md) | The problem, the method, and the open questions |
| [`docs/testing.md`](docs/testing.md) | Each claim and its test |
| [`docs/adr/`](docs/adr/) | Each decision, with its reasons |

## Contribute

A report of a wrong verdict is the most valuable report. [`CONTRIBUTING.md`](CONTRIBUTING.md) says how to send one, and how to build, test, and propose a change. [`SECURITY.md`](SECURITY.md) says how to report a security problem. [`CHANGELOG.md`](CHANGELOG.md) has the changes of each version.

## License

[Apache License 2.0](LICENSE)
