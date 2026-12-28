# agentab

Compare two versions of an AI agent on the same tasks: the version that you have now (the **baseline**) and the new version (the **candidate**). agentab tells you if the candidate is better, worse, or not different, by how much, and how sure it is.

It separates a real change from the normal variation between runs. It says "not known" when the data are not sufficient.

> **Status: the first command works, and there is no release yet.** `agentab noise` shows the noise of one version. The comparison command is planned. The numbers on this page are real, and you can reproduce them now (see [Reproduce the numbers](#reproduce-the-numbers)).

## The problem

An agent does not give the same result each time. Run the same version on the same tasks two times, and the scores are different.

We measured this on public results: 17 agent versions, 97 tasks, 4 runs for each task, each result checked by code. (104 of the 6,596 runs have no result because of infrastructure errors.)

| What we measured | Result |
|---|---|
| Tasks where two runs of the **same** version give a different result | 10% to 24% (median 17%) |
| Two single runs of the **same** version: the pass rates differ by 3 points or more | in 53% of the comparisons |
| Two single runs of the **same** version: the pass rates differ by 5 points or more | in 26% of the comparisons |

Thus, when you change a model, a prompt, or a tool and the score moves by 3 points, you cannot tell if your change did that. One run against one run shows a difference of that size in about half of the cases, with no change at all.

## What agentab does today: see your noise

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
               5.8 points with the runs in these files
               4.1 points with two times the runs
```

This is the real output for one version from the public results ([Reproduce the numbers](#reproduce-the-numbers) shows how to get these four files). It tells you if a difference that you saw can be noise. The last lines are an estimate of what these tasks can show at best: with 97 tasks and 4 runs for each task, a comparison finds a change of about 6 points in 80% of the cases, and it finds a smaller change less frequently.

Other tools also report the noise between runs. This command is the first step to the comparison. It is not the part of agentab that is new.

### The input

agentab reads two formats, and it finds the format of each file from its content:

- **A plain file**: one JSON object for each run, one for each line. A score is a number from 0 to 1.

  ```json
  {"task": "refund-017", "score": 1}
  {"task": "refund-018", "score": 0}
  {"task": "refund-019", "lost": true}
  ```

  A run is lost when it has no score because of a fault outside the agent. A lost run is counted and shown, and it is not used as a score. The optional fields are `run`, `agent`, and `version`.

- **The JSON log of [Inspect AI](https://inspect.aisi.org.uk/)**. Write the log as JSON with `inspect eval --log-format json`, or convert a log that you have with `inspect log convert --to json --output-dir DIR FILE`. agentab cannot read the default `.eval` file. The log must have one scorer. If an eval stopped and you ran it again with a retry, give only the log of the retry: it has all runs, and agentab stops when two logs have the same runs.

Each file is one execution of the eval, so four files give four runs for each task. One file with more than one run for each task is also accepted. [`docs/design.md`](docs/design.md) has all rules.

`--format json` gives the same report as JSON for a program. The exit code is 0 for a report and 3 for an error.

### Limits of the noise report

- It needs two runs or more for each task. With two runs, a task that changes its result in few runs can look stable.
- It gives the last four numbers only when 3 or more tasks have different results between their runs. With fewer, the data cannot show the size of the noise, and the report says so.
- "The smallest change" is the best case: a candidate that changes each task by the same amount. The real number is higher.
- The test of the noise report is for the size of 95% of the differences. The share "3 points or more" and "the smallest change" are estimates with no test against the truth yet. The test of the smallest change comes with the `compare` command. When few tasks have noise, these two numbers are too high on average ([ADR 0006](docs/adr/0006-the-numbers-of-the-noise-report.md)).
- It takes the scores as true, and it takes lost runs as lost by chance.

## Planned: compare two versions

You give it the results of the two versions on the same tasks. It gives you a verdict.

```
$ agentab compare --baseline base1.jsonl base2.jsonl base3.jsonl base4.jsonl \
                  --candidate cand1.jsonl cand2.jsonl cand3.jsonl cand4.jsonl

  verdict      better
  difference   +9.0 points   (95% interval: +1.1 to +16.9)
  pass rate    39.7% -> 48.7%
  tasks        97 shared by the two versions, 4 runs for each task
  noise        two runs of the same version differ on 18% of the tasks
  quality      same tasks, repeated runs, no control
```

This is the planned output, with the numbers of a real pair of versions from the public results. Each file is one execution of the eval, so four files give four runs for each task. The format can change before the first release.

There are four verdicts:

| Verdict | Meaning |
|---|---|
| `better` | The candidate is better. The interval tells you by how much. |
| `worse` | The candidate is worse. |
| `not different` | Any difference is smaller than your margin. The margin is the smallest difference that is important to you. |
| `not known` | The data cannot tell. agentab says how many more tasks or runs are necessary. |

The exit code follows the verdict, and the output is also available as JSON. Thus a CI job, a release step, or an agent that tunes prompts can act on it.

## What agentab does not do

- It does not run your agent. Use your own runner (your eval tool), and give agentab the result files.
- It does not write tasks or score answers. Each run must already have a score.
- It does not split traffic and it does not control a release.
- It does not store data and it has no dashboard.

agentab reads files and gives a verdict. You decide what to do with the verdict.

## How agentab will earn your trust

A tool that gives verdicts must prove them. This is the plan, and the first part exists now:

- **The task is the unit.** Ten runs of one task do not count as ten tasks. This is important: in the public results, a method that counts runs as tasks reports a difference in up to 19% of the comparisons where there is none on average. You can reproduce this number now.
- **Each claim gets a test before it goes on this page as a fact.** The main one: when the candidate is not better and not worse on average, agentab must say `better` or `worse` in not more than about 5% of the comparisons. For the noise report, the test is: the size that the report gives for 95% of the differences holds for new runs, in a simulation with 90 shapes of data (`make prove`).
- **A second implementation checks the numbers.** A small Python script in [`validation/`](validation/) calculates the comparison independently. It exists now. The tests will compare the Go code with it. For the noise report this check exists: the numbers of agentab agree with the reference for the 17 public versions, with three differences that come from the random draws of the reference ([`validation/README.md`](validation/README.md)).
- **`not known` is a valid answer.** agentab will not give a verdict that the data cannot support.

[`docs/testing.md`](docs/testing.md) describes the full method. [`docs/design.md`](docs/design.md) describes the design and its limits.

## Reproduce the numbers

The numbers on this page come from the scripts in [`validation/tau2/`](validation/tau2/). They need Python 3 and `curl`, and no other package.

```sh
sh validation/tau2/reproduce.sh
```

The script downloads the public results (about 3 MB), runs the checks (about 3 minutes), and compares the outputs with the recorded outputs in the repository. [`validation/README.md`](validation/README.md) explains the data and the outputs.

To get the noise report of agentab for the same data, you need Go 1.25 or later:

```sh
make build
sh validation/tau2/noise_check.sh
bin/agentab noise validation/tau2/out/plain/claude-opus-4-8_sierra_2026-08-04/run*.jsonl
```

The second command converts the public results to plain files, runs `agentab noise` on each of the 17 versions, and compares the numbers with the reference. The third command prints the report at the top of this page.

## Status

| Step | State |
|---|---|
| Design and test method | Written, open for comments |
| Check of the existing tools | Done |
| `agentab noise`, with a reader for the JSON log of Inspect AI | Works. Not released. |
| `agentab compare` | Planned |
| Proof on public data | Planned |
| First release | Planned |
| More readers | After the release, by request |

## License

[Apache License 2.0](LICENSE)
