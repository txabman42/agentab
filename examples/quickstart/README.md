# A first verdict: an eval that makes result files

agentab does not run an agent. It reads the result files that your eval writes. This folder shows the smallest eval that writes them, and has its result files, so that you can get a first verdict before you have an eval of your own.

| File | What it is |
|---|---|
| [`eval.py`](eval.py) | A small eval loop in Python, with no package. It runs two versions of a toy agent on 100 tasks, 4 times for each version, and writes one file for each execution. |
| [`results/`](results/) | The files that `eval.py` writes: 4 files for the baseline and 4 for the candidate. |
| [`want.txt`](want.txt) | The report of `agentab compare` for these files. |
| [`test.sh`](test.sh) | The test: `eval.py` makes the files of `results/`, and agentab gives the report of `want.txt`. `make check` runs it. |

The agent is a toy. It has no model: each task has a fixed chance of a correct answer, and the candidate has a higher chance on about half of the tasks. The results are invented. They show how agentab works, and they are not evidence for it. The evidence is in [`docs/evidence.md`](../../docs/evidence.md).

## Try it

In the folder of the repository:

```sh
agentab compare --baseline examples/quickstart/results/baseline/*.jsonl \
                --candidate examples/quickstart/results/candidate/*.jsonl
```

The verdict is `better`. The report also shows the lost runs, and the noise between the runs of each version.

To see the noise of one version:

```sh
agentab noise examples/quickstart/results/baseline/*.jsonl
```

## Use the loop for your agent

Copy `eval.py`, and replace the three parts that have the mark `REPLACE`:

1. **The tasks.** Each task needs an identifier that is the same for the two versions and for each run.
2. **The call of your agent.** One version, one task, one answer.
3. **Your scorer.** A number from 0 (wrong) to 1 (correct).

Keep the loop. It does three things that agentab needs:

- **One file for each execution of the eval,** in one folder for each version. With 2 executions or more for each version, agentab can measure the noise.
- **A line for each run.** A wrong answer, or an agent that stops with no answer, is a run with score 0. Only a fault outside the agent (for example a timeout of an API) is a lost run. The loop writes it as `{"task": "...", "lost": true}`. If you leave it out, agentab cannot see it.
- **Nothing changes but the version.** The same tasks, the same scorer, and the same environment for the baseline and for the candidate.

Then run it, and compare:

```sh
python3 eval.py results
agentab compare --baseline results/baseline/*.jsonl --candidate results/candidate/*.jsonl
```

If you use Inspect AI, you do not need this loop: [`docs/guide.md`](../../docs/guide.md#with-inspect-ai) has the two commands.

## Limits of the example

- The loop runs the tasks one after the other, and it keeps no state. An eval that runs for hours needs more: runs in parallel, and a way to continue after a stop. A runner does that.
- A toy eval that is too small gives `not known`, as a real one does. [`docs/limits.md`](../../docs/limits.md) has the numbers.
