"""The eval for the logs retry-1.json and retry-2.json. make_logs.py uses it.

It is in its own file because the retry of an eval loads the eval again from its file.
The solver calls no model. It gives the answer of the table ANSWERS. While the
environment variable AGENTAB_RETRY is not set, it fails for the run FAILS.
"""
import os

from inspect_ai import Task, task
from inspect_ai.dataset import Sample
from inspect_ai.model import ModelOutput
from inspect_ai.scorer import match
from inspect_ai.solver import solver

Y, N = True, False
ANSWERS = {"t01": [Y, N], "t02": [Y, Y], "t03": [N, Y], "t04": [N, N]}
FAILS = ("t02", 2)


@solver
def from_table():
    async def solve(state, generate):
        task_id, run = str(state.sample_id), state.epoch
        if (task_id, run) == FAILS and "AGENTAB_RETRY" not in os.environ:
            raise RuntimeError("infrastructure error made by retry_task.py for task %s, run %d" % (task_id, run))
        state.output = ModelOutput.from_content(model="mockllm/model", content="yes" if ANSWERS[task_id][run - 1] else "no")
        return state
    return solve


@task
def retry_probe():
    dataset = [Sample(id=t, input="Task %s. Answer with the word yes." % t, target="yes") for t in ANSWERS]
    return Task(dataset=dataset, solver=from_table(), scorer=match())
