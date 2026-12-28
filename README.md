# agentab

Compare two versions of an AI agent on the same tasks: the version that you have now (the **baseline**) and the new version (the **candidate**). agentab tells you if the candidate is better, worse, or not different, by how much, and how sure it is.

It separates a real change from the normal variation between runs. It says "not known" when the data are not sufficient.

> **Status: design stage.** No comparison command is available yet. This page describes what agentab will do. The numbers on this page are real, and you can reproduce them now (see [Reproduce the numbers](#reproduce-the-numbers)).

## The problem

An agent does not give the same result each time. Run the same version on the same tasks two times, and the scores are different.

We measured this on public results: 17 agent versions, 97 tasks, 4 runs for each task, each result checked by code. (104 of the 6,596 runs have no result because of infrastructure errors.)

| What we measured | Result |
|---|---|
| Tasks where two runs of the **same** version give a different result | 10% to 24% (median 17%) |
| Two single runs of the **same** version: the pass rates differ by 3 points or more | in 53% of the comparisons |
| Two single runs of the **same** version: the pass rates differ by 5 points or more | in 26% of the comparisons |

Thus, when you change a model, a prompt, or a tool and the score moves by 3 points, you cannot tell if your change did that. One run against one run shows a difference of that size in about half of the cases, with no change at all.

## What agentab will do

### First: see your noise

Run your eval two times or more with the same version, and give agentab the result files.

```
$ agentab noise run1.jsonl run2.jsonl run3.jsonl run4.jsonl

  tasks        97, 4 runs for each task
  pass rate    39.7%
  noise        two runs differ on 17% of the tasks
               31% of the tasks pass in some runs and fail in others
  one run against one run, with no change at all
               a difference of 3 points or more in 53% of the cases
               95% of the differences are below 8.2 points
```

This is the planned output, with the real numbers of one version from the public results. It tells you if a difference that you saw can be noise.

### Then: compare two versions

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
- **Each claim gets a test before it goes on this page as a fact.** The main one: when the candidate is not better and not worse on average, agentab must say `better` or `worse` in not more than about 5% of the comparisons.
- **A second implementation checks the numbers.** A small Python script in [`validation/`](validation/) calculates the comparison independently. It exists now. The tests will compare the Go code with it.
- **`not known` is a valid answer.** agentab will not give a verdict that the data cannot support.

[`docs/testing.md`](docs/testing.md) describes the full method. [`docs/design.md`](docs/design.md) describes the design and its limits.

## Reproduce the numbers

The numbers on this page come from the scripts in [`validation/tau2/`](validation/tau2/). They need Python 3 and `curl`, and no other package.

```sh
sh validation/tau2/reproduce.sh
```

The script downloads the public results (about 3 MB), runs the checks (about 3 minutes), and compares the outputs with the recorded outputs in the repository. [`validation/README.md`](validation/README.md) explains the data and the outputs.

## Status

| Step | State |
|---|---|
| Design and test method | Written, open for comments |
| Check of the existing tools | Next |
| `agentab noise`, with a reader for the result files of one common runner | Planned |
| `agentab compare` | Planned |
| Proof on public data | Planned |
| First release | Planned |
| More readers | After the release, by request |

## License

[Apache License 2.0](LICENSE)
