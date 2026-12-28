"""Make the test files of the reader for Inspect AI with the real runner.

Runner: inspect-ai 0.3.298 (the Dockerfile in this folder sets the version).
The script uses the provider mockllm/model. It calls no model, it needs no key,
and it runs with no network. make.sh runs it in a container.

Each eval has a table that says what the mock model answers for each task and
each run ("yes" passes, "no" fails). The script writes expected.json from these
tables, not from the logs. The test for claim C8 compares the runs that the
reader gives with expected.json.

Usage (in the container): python /work/make_logs.py /work/out
"""
import json
import os
import re
import subprocess
import sys

from inspect_ai import Task, eval, eval_retry
from inspect_ai.dataset import Sample
from inspect_ai.model import ModelOutput, ModelUsage, get_model
from inspect_ai.scorer import Score, includes, match, mean, scorer
from inspect_ai.solver import generate, solver

import retry_task

OUT = sys.argv[1]
EXPECTED = {}
SUMMARY = []


@solver
def tell_run():
    """Put the number of the run (the epoch) into the prompt, so that the mock model can see it."""
    async def solve(state, generate):
        state.user_prompt.text = "%s Run %d." % (state.user_prompt.text, state.epoch)
        return state
    return solve


def mock(answers, errors=(), calls=None):
    """A mock model. answers[task][run - 1] is True for "yes" and False for "no".

    For a (task, run) in errors the call of the model fails. The runner records an error
    for this run, and the run has no score.
    """
    def answer(input, tools, tool_choice, config):
        text = str(input[-1].content)
        task = re.search(r"Task (\S+)\.", text).group(1)
        run = int(re.search(r"Run (\d+)\.", text).group(1))
        if calls is not None:
            calls.append((task, run))
        if (task, run) in errors:
            raise RuntimeError("infrastructure error made by make_logs.py for task %s, run %d" % (task, run))
        output = ModelOutput.from_content(model="mockllm/model", content="yes" if answers[task][run - 1] else "no")
        # Without a usage, the mock provider counts tokens with a package that downloads a file.
        output.usage = ModelUsage(input_tokens=1, output_tokens=1, total_tokens=2)
        return output
    return answer


def samples(tasks, with_id=True):
    return [Sample(id=t if with_id else None, input="Task %s. Answer with the word yes." % t, target="yes") for t in tasks]


@scorer(metrics=[mean()])
def given(values):
    """A scorer that gives the value of the table for each task."""
    async def score(state, target):
        return Score(value=values[str(state.sample_id)])
    return score


def run_eval(name, answers, expected, epochs=1, with_id=True, eval_name="probe", model="mockllm/model",
             errors=(), scorers=None, log_format="json", calls=None, **options):
    """Run one eval, move its log to OUT/name, and record what the reader must give for it."""
    log_dir = os.path.join(OUT, "tmp-" + name)
    task = Task(dataset=samples(list(answers), with_id), solver=[tell_run(), generate()],
                scorer=scorers if scorers is not None else match(), name=eval_name)
    logs = eval(task, model=get_model(model, custom_outputs=mock(answers, errors, calls)), epochs=epochs,
                log_dir=log_dir, log_format=log_format, display="none", **options)
    keep(name, logs[0], expected(calls) if callable(expected) else expected)
    os.rmdir(log_dir)


def keep(name, log, expected):
    """Move the log to OUT/name and record what the reader must give for it."""
    # The summary comes first: for the format "eval", the runner reads the file again for the samples.
    SUMMARY.append("%-22s status %-8s samples in the log %2d  dataset.samples %s  sample_ids %s  epochs %s  limit %s" % (
        name, log.status, len(log.samples or []), log.eval.dataset.samples, log.eval.dataset.sample_ids,
        log.eval.config.epochs, log.eval.config.limit))
    os.replace(log.location.replace("file://", ""), os.path.join(OUT, name))
    EXPECTED[name] = expected


def runs(answers, lost=(), failed=()):
    """The runs that the tables give: one for each task and each run number.

    A run in lost has no score. A run in failed has the score 0, for each answer of the table.
    """
    out = []
    for task, row in answers.items():
        for i, ok in enumerate(row):
            if (task, i + 1) in lost:
                out.append({"task": task, "run": i + 1, "lost": True})
            else:
                out.append({"task": task, "run": i + 1, "score": 1 if ok and (task, i + 1) not in failed else 0})
    return {"runs": out}


Y, N = True, False

# All pass. The samples have no identifier, so the runner gives the numbers 1, 2, 3.
answers = {"1": [Y], "2": [Y], "3": [Y]}
run_eval("all-pass.json", answers, runs(answers), with_id=False)

# Some fail.
answers = {"t01": [Y], "t02": [N], "t03": [Y], "t04": [N]}
run_eval("some-fail.json", answers, runs(answers))

# Repeated runs: 3 epochs.
answers = {"t01": [Y, Y, Y], "t02": [Y, N, Y], "t03": [N, N, N], "t04": [N, Y, N]}
run_eval("epochs.json", answers, runs(answers), epochs=3)

# Two executions of the same eval: two files.
answers = {"t01": [Y], "t02": [Y], "t03": [N], "t04": [Y]}
run_eval("execution-1.json", answers, runs(answers))
answers = {"t01": [Y], "t02": [N], "t03": [N], "t04": [N]}
run_eval("execution-2.json", answers, runs(answers))

# Runs with an error of the runner. The eval continues (fail_on_error=False).
answers = {"t01": [Y, N], "t02": [Y, Y], "t03": [N, Y]}
errors = {("t02", 1), ("t03", 2)}
run_eval("sample-errors.json", answers, runs(answers, lost=errors), epochs=2, errors=errors, fail_on_error=False)

# A run with an error of the runner that also gets a score (score_on_error=True).
# The model gave no answer, so the scorer gives a fail. The table says "yes" for this run.
answers = {"t01": [Y, N], "t02": [Y, Y]}
errors = {("t02", 1)}
run_eval("error-with-score.json", answers, runs(answers, failed=errors), epochs=2, errors=errors,
         fail_on_error=False, score_on_error=True)

# An error stops the eval (the default). One run at a time, so the order is fixed.
# The runs that the mock model did not get are not in the log. They are lost runs.
answers = {"t01": [Y, N], "t02": [N, Y], "t03": [Y, Y]}
errors = {("t02", 1)}
calls = []
run_eval("stopped.json", answers,
         lambda done: runs(answers, lost={(t, r + 1) for t in answers for r in range(2) if (t, r + 1) not in done or (t, r + 1) in errors}),
         epochs=2, errors=errors, calls=calls, max_samples=1)

# An eval that stops with an error, and its retry. The retry writes a second log. The second
# log has all runs: it has again the runs that ended in the first log, with the same "uuid".
# One run at a time: run 1 of each task, then run 2 of each task. The first eval fails for
# task t02, run 2, so that run and the runs after it have no score in the first log.
answers = retry_task.ANSWERS
log_dir = os.path.join(OUT, "tmp-retry")
first = eval(retry_task.retry_probe(), model="mockllm/model", epochs=2, log_dir=log_dir, log_format="json",
             display="none", max_samples=1)[0]
os.environ["AGENTAB_RETRY"] = "1"
second = eval_retry(first, log_dir=log_dir, log_format="json", display="none", max_samples=1)[0]
keep("retry-1.json", first, runs(answers, lost={("t02", 2), ("t03", 2), ("t04", 2)}))
keep("retry-2.json", second, runs(answers))
os.rmdir(log_dir)

# A limit: the eval uses the first 3 of the 5 samples only.
answers = {"t01": [Y], "t02": [N], "t03": [Y], "t04": [N], "t05": [Y]}
first = {t: answers[t] for t in ("t01", "t02", "t03")}
run_eval("limit.json", answers, runs(first), limit=3)

# The same eval with a different name, and with a different model name.
answers = {"t01": [Y], "t02": [N]}
run_eval("other-eval.json", answers, runs(answers), eval_name="probe-b")
run_eval("other-model.json", answers, runs(answers), model="mockllm/other")

# Two scorers. The reader must refuse this log, because it cannot know which score to use.
run_eval("two-scorers.json", answers, {"error": "more than one scorer"}, scorers=[match(), includes()])

# The types of value that a scorer can give.
values = {"t01": 0.25, "t02": 1, "t03": True, "t04": False, "t05": "P", "t06": "N", "t07": "C", "t08": "I"}
want = {"t01": 0.25, "t02": 1, "t03": 1, "t04": 0, "t05": 0.5, "t06": 0, "t07": 1, "t08": 0}
answers = {t: [Y] for t in values}
run_eval("value-types.json", answers, {"runs": [{"task": t, "run": 1, "score": want[t]} for t in values]}, scorers=given(values))

# Values that the reader must refuse.
# The runner writes a score that is not a number as the word NaN or Infinity, which is not JSON.
for name, value, error in (("value-object.json", {"a": 1, "b": 0}, "object"), ("value-list.json", [1, 0], "list"),
                           ("value-text.json", "maybe", "maybe"), ("value-range.json", 7, "from 0 to 1"),
                           ("value-nan.json", float("nan"), "NaN"), ("value-infinity.json", float("inf"), "Infinity")):
    answers = {"t01": [Y]}
    run_eval(name, answers, {"error": error}, scorers=given({"t01": value}))

# A sample that the user excluded after the eval, with the command of the runner.
# The runner writes its score as NaN, so the reader refuses this log also.
answers = {"t01": [Y, N], "t02": [N, Y]}
run_eval("excluded.json", answers, {"error": "NaN"}, epochs=2)
subprocess.run(["inspect", "log", "exclude", os.path.join(OUT, "excluded.json"), "--sample", "t01", "--epoch", "1",
                "--reason", "test file of agentab", "--author", "make_logs.py"], check=True, stdout=subprocess.DEVNULL)

# The default log format of the runner, which the reader does not read.
run_eval("default-format.eval", {"t01": [Y]}, {"error": "inspect log convert"}, log_format="eval")

with open(os.path.join(OUT, "expected.json"), "w", encoding="utf-8") as f:
    json.dump({"runner": "inspect-ai 0.3.298", "files": EXPECTED}, f, indent=1)
    f.write("\n")
print("\n".join(SUMMARY))
print("calls of the mock model in stopped.json:", calls)
