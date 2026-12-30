# agentab

**Is the new version of your AI agent better, or is the difference only noise?**

agentab is a command-line tool. It compares two versions of an agent on the same tasks: the version that you have now (the **baseline**) and the new version (the **candidate**). Your eval runs the agent and scores each run. agentab reads the result files and gives a verdict: `better`, `worse`, `not different`, or `not known`. It tells you by how much, and how sure it is.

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

[Guide](docs/guide.md) | [Limits](docs/limits.md) | [Evidence](docs/evidence.md) | [Questions](#questions)

## Why you need it

An agent does not give the same result each time. Run the same version on the same tasks two times, and the scores are different. We measured this on public results of three benchmarks, with 36 agent versions:

| What we measured | Result |
|---|---|
| Tasks where two runs of the **same** version give a different result | 10% to 24% |
| Two single runs of the **same** version on about 90 tasks: the pass rates differ by 3 points or more | in 42% to 60% of the comparisons |

So when you change a model, a prompt, or a tool and the score moves by 3 points, you cannot tell if your change did that. With about 90 tasks, one run against one run shows a difference of that size in about half of the cases, with no change at all.

agentab separates a real change from this noise. When the data are not sufficient, it says `not known` and tells you what is missing.

## Install

With Go 1.25 or later:

```sh
go install github.com/txabman42/agentab/cmd/agentab@latest
```

Without Go: each [release](https://github.com/txabman42/agentab/releases) has a binary for Linux and for macOS (amd64 and arm64). The binaries have no signature of a developer, so macOS can refuse to start one: the [install notes](docs/guide.md#install) say what to do. There is no binary for Windows, and agentab is not tested on Windows.

## Quick start

1. Run your eval with the baseline and with the candidate on the same tasks, two times or more for each version.
2. Write the results as files, one file for each execution of the eval. A file has one line for each run (one task, done one time), and each line is a JSON object with a `task` and a `score` from 0 to 1:

   ```json
   {"task": "refund-017", "score": 1}
   {"task": "refund-018", "score": 0}
   {"task": "refund-019", "lost": true}
   ```

   Write `"lost": true` for a run that gave no result. agentab also reads the JSON log of [Inspect AI](https://inspect.aisi.org.uk/). [The input](docs/guide.md#the-input) has the rules.
3. Compare:

   ```sh
   agentab compare --baseline base/*.jsonl --candidate cand/*.jsonl
   ```

Each verdict has an exit code, so a script or a CI job can use it:

| Verdict | Exit code | Meaning |
|---|---|---|
| `better` | 0 | The candidate is better. The interval tells you by how much. |
| `worse` | 1 | The candidate is worse. |
| `not different` | 0 | Any difference is smaller than your margin. Possible only when you set a margin. |
| `not known` | 2 | The data cannot tell. agentab gives the cause, and what is missing. |

An error gives exit code 3 and no report.

## What more it does

| You want to | Use | Details |
|---|---|---|
| See how much noise your eval has, before you compare | `agentab noise FILE...` | [The noise of one version](docs/guide.md#see-the-noise-of-one-version) |
| Get `not different` when a difference is too small to be important | `--margin POINTS` | [The margin](docs/guide.md#the-margin) |
| Keep a change of the environment out of the verdict when the runs of the baseline are old | `--control FILE...` (new runs of the baseline) | [The control](docs/guide.md#the-control) |
| Read the report in a program | `--format json` | [The JSON output](docs/guide.md#the-json-output) |
| Pass or fail a CI job from the verdict | a script that you can copy (by default, `worse` and `not known` fail the job) | [`examples/ci/`](examples/ci/) |

## Limits

Read these before you use a verdict. [`docs/limits.md`](docs/limits.md) has all limits, with their numbers.

- **The verdict is for the kind of work that the tasks are a sample of.** If your tasks are not like the real use of the agent, the verdict does not extend to the real use.
- **agentab is more careful than the planned 5% of false alarms, and that has a cost.** A false alarm is a verdict `better` or `worse` when there is no difference on average. For agentab, a wrong verdict is worse than `not known`, so with few tasks you get `not known` frequently. In the simulation with a true difference of 10 points, it says `better` or `worse` in 73.1% of the comparisons with 100 tasks, in 33.0% with 50 tasks, and in 2.5% with 20 tasks.
- **One known shape of data is above the planned rate.** [`docs/limits.md`](docs/limits.md#where-the-rate-of-false-alarms-is-higher) describes the shape and gives its rates.
- **It takes the scores as true,** and it cannot see a change of the environment unless you give a control.
- **Many comparisons add false alarms.** If you compare many candidates and keep the best one, run the winner again against the baseline, with new runs.
- **The evidence from real results is for scores of pass and fail.** For other scores the evidence is the simulation.

## Why you can trust a verdict

A tool that gives verdicts must prove them. The main claim of agentab: when there is no difference on average, it says `better` or `worse` in not more than the planned rate.

- A simulation with 2,280 shapes of data tests it. One known shape is the exception.
- With 36 agent versions and 152 pairs of versions from three benchmarks, agentab says `better` or `worse` in 1.3% to 3.9% of the comparisons on public results (the limit of the tests is 6.0%) when there is no difference on average.
- A second implementation in Python, with no shared code, checks the numbers. For each of the 152 pairs, agentab gives the same numbers and the same verdict.
- Reviewers who did not write the code look for data that give a confident wrong verdict.
- Each output and each number on this page has a recorded output or a line of the code as its source, and a test fails when they do not agree.

[`docs/evidence.md`](docs/evidence.md) has the evidence, and the commands that make each number again.

## Questions

### Does agentab run my agent, or score the answers?

No. Use your own runner (your eval tool), and give agentab the result files. It does not split traffic, control a release, or store data. It compares the score only, not cost or duration.

### How many tasks and runs do I need?

That depends on the noise of your agent, and on the size of the change that you look for. Give the result files of two executions or more of the baseline to `agentab noise`: it tells you the smallest change that a comparison on your tasks could show, in the best case. Then compare with a margin: a `not known` because of too few data says how many tasks are necessary. agentab gives no number of runs. One run for each version is valid, but the interval is wide.

### What do I do with `not known`?

Read the lines `cause` and `missing` of the report. They say why the data cannot tell, and what is missing: for example more tasks, a margin, or new runs for the lost runs. `not known` is not an error, and it does not mean that the candidate is as good as the baseline. It keeps you from a decision that the data do not support.

### Why is a comparison of two pass rates not sufficient?

Because of the noise: see [Why you need it](#why-you-need-it). A tool must also count repeated runs correctly. In the public results, a method that counts each pair of runs as a unit reports a difference in up to 18.9% of the comparisons where there is none on average. agentab uses the task as the unit: ten runs of one task do not count as ten tasks.

### Does it work with scores that are not pass and fail?

Yes. Each run has a `score` from 0 to 1. agentab never changes a score: divide a score with a different range by its maximum. For such scores the evidence is the simulation, and the known shape in the [limits](docs/limits.md#where-the-rate-of-false-alarms-is-higher) has such scores.

## Documentation

| Page | What it has |
|---|---|
| [`docs/guide.md`](docs/guide.md) | Each command and option, the input formats, and what agentab does with the data |
| [`docs/limits.md`](docs/limits.md) | All limits, with their numbers |
| [`docs/evidence.md`](docs/evidence.md) | The evidence, the results on public data, and how to make each number again |
| [`docs/design.md`](docs/design.md) | The problem, the method, and the open questions |
| [`docs/testing.md`](docs/testing.md) | Each claim and its test |
| [`docs/adr/`](docs/adr/) | Each decision, with its reasons |
| [`docs/references.md`](docs/references.md) | The sources of the method and of the public data |
| [`CHANGELOG.md`](CHANGELOG.md) | The changes of each version |

## Contribute

A report of a wrong verdict is the most valuable report: the issue form asks for the data, or for a script that makes data of the same shape. [`CONTRIBUTING.md`](CONTRIBUTING.md) says how to build, test, and propose a change. [`SECURITY.md`](SECURITY.md) says how to report a security problem.

## License

[Apache License 2.0](LICENSE)
