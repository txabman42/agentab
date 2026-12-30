#!/usr/bin/env python3
"""A small eval that writes result files for agentab.

Usage: python3 eval.py [FOLDER]     The default folder is "results".

It runs two versions of an agent on the same tasks, 4 times for each version. It
writes one file for each execution of the eval:

    FOLDER/baseline/run1.jsonl  ...  FOLDER/baseline/run4.jsonl
    FOLDER/candidate/run1.jsonl ...  FOLDER/candidate/run4.jsonl

Then compare the two versions:

    agentab compare --baseline FOLDER/baseline/*.jsonl --candidate FOLDER/candidate/*.jsonl

The agent in this file is a toy. It has no model: each task has a fixed chance of a
correct answer, and the candidate has a higher chance on about half of the tasks.
To use the loop with your agent, replace the three parts that have the mark REPLACE:
the tasks, the call of your agent, and your scorer. Keep the loop as it is.
It needs Python 3 and no package.
"""

import json
import os
import random
import sys

VERSIONS = ["baseline", "candidate"]

# Executions of the eval for each version. With 2 or more, agentab can measure the
# noise: how much the score of one version changes when nothing changed.
RUNS = 4


class InfrastructureError(Exception):
    """A fault outside the agent, for example a timeout of an API. It makes a lost run."""


def load_tasks():
    """REPLACE: return your tasks.

    Each task needs an identifier that is the same for the two versions and for each
    run, because agentab compares the two versions task by task. Use the same tasks
    for the baseline and for the candidate.
    """
    toy = random.Random(1)
    tasks = []
    for number in range(1, 101):
        chance = toy.random()
        gain = 0.3 if toy.random() < 0.5 else 0.0
        tasks.append({
            "id": "refund-%03d" % number,
            "expected": "approve",
            "chance": {"baseline": chance, "candidate": min(1.0, chance + gain)},
        })
    return tasks


def run_agent(version, task, toy):
    """REPLACE: run one version of your agent on one task, and return its answer.

    Raise InfrastructureError only for a fault outside the agent. A wrong answer, or
    an agent that stops with no answer, is not a lost run: it is a run with score 0.
    """
    if toy.random() < 0.01:
        raise InfrastructureError("the toy API did not answer")
    if toy.random() < task["chance"][version]:
        return task["expected"]
    return "refuse"


def score(task, answer):
    """REPLACE: your scorer. Return a number from 0 (wrong) to 1 (correct)."""
    return 1 if answer == task["expected"] else 0


def main():
    folder = sys.argv[1] if len(sys.argv) > 1 else "results"
    tasks = load_tasks()
    for version in VERSIONS:
        os.makedirs(os.path.join(folder, version), exist_ok=True)
        for run in range(1, RUNS + 1):
            # The toy agent gets a fixed seed, so that this example gives the same
            # files each time. A real agent needs no such thing.
            toy = random.Random(100 * VERSIONS.index(version) + run)
            path = os.path.join(folder, version, "run%d.jsonl" % run)
            with open(path, "w", encoding="utf-8", newline="\n") as file:
                for task in tasks:
                    try:
                        answer = run_agent(version, task, toy)
                        line = {"task": task["id"], "score": score(task, answer)}
                    except InfrastructureError:
                        # Write the lost run. If you leave it out, agentab cannot see it.
                        line = {"task": task["id"], "lost": True}
                    file.write(json.dumps(line) + "\n")
    print("%d files are in %s. Now run:" % (len(VERSIONS) * RUNS, folder))
    print("  agentab compare --baseline %s/baseline/*.jsonl --candidate %s/candidate/*.jsonl" % (folder, folder))


if __name__ == "__main__":
    main()
