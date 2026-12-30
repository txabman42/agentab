# Why you can trust a verdict

A tool that gives verdicts must prove them. This page has the evidence, the results on public data, and the commands that make each number again. The last item of the first list says what is not proved. [`limits.md`](limits.md) has the limits of a verdict, and [`testing.md`](testing.md) has each claim with its test.

## The evidence

- **Each claim has a test before it is in the README or in one of its pages as a fact.** The main claim: when the candidate is not better and not worse on average, agentab says `better` or `worse` in not more than the planned rate. A simulation with 2,280 shapes of data tests it (`make prove`). In each shape with no difference on average, the rate is not more than 4.93%. The exception is the known shape in the [limits](limits.md#where-the-rate-of-false-alarms-is-higher).
- **The same test on real results.** Three public data sets, with 36 agent versions and 152 pairs of versions. The design did not see two of the data sets: their checks and limits were written before a script read a score ([`validation/README.md`](../validation/README.md) states one exception).
- **The task is the unit.** Ten runs of one task do not count as ten tasks. In the public results, a method that counts each pair of runs as a unit reports a difference in up to 18.9% of the comparisons where there is none on average.
- **A second implementation checks the numbers.** A Python script in [`validation/`](../validation/), with no shared code, has the full method. For each of the 152 pairs, agentab gives the same difference, the same interval, the same verdict, and the same cause.
- **Independent reviews look for wrong verdicts.** A reviewer who did not write the code looks for data that give a confident wrong verdict. The reviews found shapes of data that the simulation did not have. The method changed for most of them, and one is the known shape in the [limits](limits.md#where-the-rate-of-false-alarms-is-higher). [`testing.md`](testing.md) has what each review found.
- **The README and its pages are tested.** Each output in the README, in [`guide.md`](guide.md), in [`limits.md`](limits.md), and on this page is a recorded output of the binary, and each number has a recorded output or a line of the code as its source. A test fails when a page and its source do not agree (`readme_test.go`).
- **What is not proved:** the planned rate in the known shape. No real data with scores between 0 and 1, and no real data with a control, were tested. The simulation has the shapes that people thought of, and a next review can find more.

## What real results show

The pairs of versions of the three public data sets, by the size of the measured difference, and how many of them get `better` or `worse`:

| Measured difference | 97 tasks, 4 runs (65 pairs) | 89 tasks, 5 runs (21 pairs) | 500 tasks, 10 runs (66 pairs) |
|---|---|---|---|
| below 5 points | 0 of 26 | 0 of 4 | 10 of 18 |
| 5 to 10 points | 5 of 18 | 0 of 4 | 6 of 6 |
| 10 points or more | 20 of 21 | 12 of 13 | 42 of 42 |

With about 90 tasks and 4 or 5 runs, agentab found a difference of 10 points or more for almost all of these pairs, and a difference below 5 points for none of them. These pairs are different models and scaffolds. The change that you test can be smaller. Use `agentab noise` to see what your tasks can show.

## Reproduce the numbers

The results in the README and in its pages come from the recorded outputs in [`validation/`](../validation/). The scripts need Go, Python 3, and `curl`, and no other package. [`validation/README.md`](../validation/README.md) explains the data and each output.

```sh
make build
sh validation/tau2/readme.sh    # the three commands that the README and the guide show, on the public results (the first run downloads them)
make prove                      # the simulation, about 5 minutes
make validate                   # all checks on the three public data sets, about 45 minutes
```

After `sh validation/tau2/readme.sh`, the folder `validation/tau2/out/readme/` has the plain files of three versions, and the first command of the README is:

```sh
cd validation/tau2/out/readme
./agentab compare --baseline claude-opus-4-8_sierra_2026-08-04/run*.jsonl \
                  --candidate claude-opus-5_sierra_2026-08-04/run*.jsonl
```

## The method and its sources

The interval of the difference starts from the method of Bonett and Price for paired data, in the form for repeated runs of the Python package evalstats, with the task as the unit. agentab gives more weight to what a sample cannot show, and an exact test must confirm an interval that does not hold 0. [`references.md`](references.md) has the references of the method and of the public data sets. [`design.md`](design.md) describes the method and its limits, and [`adr/`](adr/) has each decision.
