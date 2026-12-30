"""Write the input files of the golden cases of the compare command.

The files are plain result files. This script has the tables that they come
from, so that a person can read which tasks pass in which run. It needs
Python 3 and no other package.

Usage, from this folder:  python3 -I -B make_cases.py
It writes the files again with the same content each time.
"""
import json
import os


def ids(count, width=2):
    return ["t%0*d" % (width, i) for i in range(1, count + 1)]


def write(case, name, rows):
    """rows: a list of (task, score) or (task, score, more fields). A score of None is a lost run."""
    os.makedirs(case, exist_ok=True)
    with open(os.path.join(case, name), "w", encoding="utf-8", newline="\n") as f:
        for row in rows:
            line = {"task": row[0]}
            if row[1] is None:
                line["lost"] = True
            else:
                line["score"] = row[1]
            if len(row) > 2:
                line.update(row[2])
            f.write(json.dumps(line) + "\n")


def passes(tasks, passed, more=None):
    """One run of each task: 1 for the tasks in passed, 0 for the others."""
    passed = set(passed)
    return [(t, 1 if t in passed else 0) + ((more,) if more else ()) for t in tasks]


def span(first, last, width=2):
    return ["t%0*d" % (width, i) for i in range(first, last + 1)]


# better: 20 tasks, 2 runs for each version.
t = ids(20)
write("better", "base1.jsonl", passes(t, span(1, 4)))
write("better", "base2.jsonl", passes(t, span(1, 5)))
write("better", "cand1.jsonl", passes(t, span(1, 14)))
write("better", "cand2.jsonl", passes(t, span(1, 4) + span(6, 16)))

# worse: 30 tasks, 1 run for each version.
t = ids(30)
write("worse", "base.jsonl", passes(t, span(1, 20)))
write("worse", "cand.jsonl", passes(t, span(1, 6)))

# not-different: 400 tasks, 1 run. 2 tasks get worse and 2 get better. Margin 5 points.
t = ids(400, 3)
write("not-different", "base.jsonl", passes(t, span(1, 200, 3)))
write("not-different", "cand.jsonl", passes(t, span(3, 202, 3)))

# not-known and not-known-no-margin: 40 tasks, 2 runs for each version. With a margin
# of 20 points, more tasks can make the data sufficient.
t = ids(40)
for case in ("not-known", "not-known-no-margin"):
    write(case, "base1.jsonl", passes(t, span(1, 20)))
    write(case, "base2.jsonl", passes(t, span(1, 18) + span(21, 22)))
    write(case, "cand1.jsonl", passes(t, span(1, 22)))
    write(case, "cand2.jsonl", passes(t, span(3, 24)))

# more-tasks: 40 tasks, 2 runs. The versions differ much from task to task and
# the runs have almost no noise.
write("more-tasks", "base1.jsonl", passes(t, span(1, 20)))
write("more-tasks", "base2.jsonl", passes(t, span(1, 19) + span(21, 21)))
write("more-tasks", "cand1.jsonl", passes(t, span(8, 29)))
write("more-tasks", "cand2.jsonl", passes(t, span(8, 28)))

# more-runs: 100 tasks, 2 runs. 14 tasks pass one run of two of the baseline and the two runs
# of the candidate. 6 tasks pass the two runs of the baseline and one run of two of the candidate.
# 80 tasks always pass. So few tasks have a difference, and all of the variation can be noise.
# Margin 10 points. For these data, the calculation that docs/adr/0022 removed gave "these 100
# tasks with about 2.5 times the runs". The output must give no number of runs.
t = ids(100, 3)
always = span(21, 100, 3)
write("more-runs", "base1.jsonl", passes(t, span(1, 7, 3) + span(15, 20, 3) + always))
write("more-runs", "base2.jsonl", passes(t, span(8, 14, 3) + span(15, 20, 3) + always))
write("more-runs", "cand1.jsonl", passes(t, span(1, 14, 3) + span(15, 17, 3) + always))
write("more-runs", "cand2.jsonl", passes(t, span(1, 14, 3) + span(18, 20, 3) + always))

# one-run-task: the case more-runs, but the last task has one run of the baseline. The line
# "noise" of the output is then for the tasks with two runs or more. Margin 10 points.
write("one-run-task", "base1.jsonl", passes(t, span(1, 7, 3) + span(15, 20, 3) + always))
write("one-run-task", "base2.jsonl", passes(t[:-1], span(8, 14, 3) + span(15, 20, 3) + always[:-1]))
write("one-run-task", "cand1.jsonl", passes(t, span(1, 14, 3) + span(15, 17, 3) + always))
write("one-run-task", "cand2.jsonl", passes(t, span(1, 14, 3) + span(18, 20, 3) + always))

# few-tasks: 5 tasks.
t = ids(5)
write("few-tasks", "base.jsonl", passes(t, []))
write("few-tasks", "cand.jsonl", passes(t, t))

# not-confirmed: 16 tasks, 1 run. 12 tasks get better and 4 get worse. The interval
# does not hold 0, and the exact test does not confirm it (docs/adr/0011).
t = ids(16)
write("not-confirmed", "base.jsonl", passes(t, span(13, 16)))
write("not-confirmed", "cand.jsonl", passes(t, span(1, 12)))

# no-difference: 12 tasks that pass in the two versions.
t = ids(12)
write("no-difference", "base.jsonl", passes(t, t))
write("no-difference", "cand.jsonl", passes(t, t))

# same-file: the same file for the two versions.
t = ids(12)
write("same-file", "runs.jsonl", passes(t, span(1, 7)))

# control: the environment got better between the old runs of the baseline and the new runs.
t = ids(20)
write("control", "old1.jsonl", passes(t, span(1, 6)))
write("control", "old2.jsonl", passes(t, span(1, 5) + span(7, 7)))
write("control", "new1.jsonl", passes(t, span(1, 12)))
write("control", "new2.jsonl", passes(t, span(1, 11) + span(13, 13)))
write("control", "cand1.jsonl", passes(t, span(1, 13)))
write("control", "cand2.jsonl", passes(t, span(2, 12) + span(14, 14)))

# candidate-is-baseline: the old runs of the baseline are given again as the candidate. The
# control is different, so the numbers show only the drift.
write("candidate-is-baseline", "old.jsonl", passes(t, span(1, 16)) * 2)
write("candidate-is-baseline", "new.jsonl", passes(t, span(1, 2)) * 2)

# control-is-baseline: the old runs of the baseline are given again as the control.
write("control-is-baseline", "old.jsonl", passes(t, span(1, 2)) * 2)
write("control-is-baseline", "cand.jsonl", passes(t, span(1, 16)) * 2)

# lost-runs: 20 tasks, 2 runs. The candidate has 8 lost runs of 40 (20%), on tasks that pass in its other run.
t = ids(20)
write("lost-runs", "base1.jsonl", passes(t, span(1, 3)))
write("lost-runs", "base2.jsonl", passes(t, span(1, 2) + span(4, 4)))
rows = passes(t, span(9, 9))
write("lost-runs", "cand1.jsonl", [(task, None) if task in span(1, 8) else (task, score) for task, score in rows])
write("lost-runs", "cand2.jsonl", passes(t, span(1, 8) + span(10, 10)))

# lost-runs-same-verdict: 2 lost runs do not change the verdict.
write("lost-runs-same-verdict", "base1.jsonl", passes(t, span(1, 2)))
write("lost-runs-same-verdict", "base2.jsonl", [(task, None) if task == "t20" else (task, score) for task, score in passes(t, span(1, 2))])
write("lost-runs-same-verdict", "cand1.jsonl", [(task, None) if task == "t19" else (task, score) for task, score in passes(t, span(1, 16))])
write("lost-runs-same-verdict", "cand2.jsonl", passes(t, span(1, 17)))

# scores: scores between 0 and 1, 50 tasks, 2 runs in one file for each version.
t = ids(50)
base = [0.25, 0.5, 0.0, 0.75, 0.5, 0.25, 1.0, 0.0, 0.5, 0.25] * 5
cand = [0.75, 1.0, 0.5, 1.0, 0.75, 0.75, 1.0, 0.5, 1.0, 0.5] * 5
write("scores", "base.jsonl", [(task, s) for task, s in zip(t, base)] + [(task, min(1.0, s + 0.25)) for task, s in zip(t, base)])
write("scores", "cand.jsonl", [(task, s) for task, s in zip(t, cand)] + [(task, max(0.0, s - 0.25)) for task, s in zip(t, cand)])

# not-shared: tasks that are in one version only, and a task with no score.
t = ids(14)
write("not-shared", "base.jsonl", passes(t[:12], span(1, 2)))
rows = passes(t[1:], span(2, 11))
write("not-shared", "cand.jsonl", [(task, None) if task == "t12" else (task, score) for task, score in rows])

# same-version: the two versions have the same value of the field version.
t = ids(12)
write("same-version", "base.jsonl", passes(t, span(1, 6), {"agent": "refund-agent", "version": "2026-12-01"}))
write("same-version", "cand.jsonl", passes(t, span(2, 7), {"agent": "refund-agent", "version": "2026-12-01"}))

# two-agents: the two versions have a different agent.
write("two-agents", "base.jsonl", passes(t, span(1, 2), {"agent": "refund-agent", "version": "v1"}))
write("two-agents", "cand.jsonl", passes(t, span(1, 11), {"agent": "billing-agent", "version": "v7"}))

# many-runs: one task with 50 runs and 30 tasks with 1 run.
t = ids(31)
write("many-runs", "base.jsonl", passes(t[:30], t[:30]) + [("t31", 1)] * 50)
write("many-runs", "cand.jsonl", passes(t[:30], t[:30]) + [("t31", 0)] * 50)

# same-difference: 10 tasks, 4 runs. Each task passes 0 of 4 runs of the baseline and 1 of 4 runs
# of the candidate, so the differences of the tasks have no variation.
t = ids(10)
write("same-difference", "base.jsonl", passes(t, []) * 4)
write("same-difference", "cand.jsonl", passes(t, t) + passes(t, []) * 3)

# Errors.
t = ids(12)
good = passes(t, span(1, 6))
for case in ("error-no-baseline", "error-no-candidate", "error-unknown-option", "error-margin-value", "error-margin-zero",
             "error-margin-no-value", "error-format-value", "error-file-with-no-option", "error-no-such-file",
             "error-control-no-file", "error-margin-not-decimal", "error-margin-too-small", "error-margin-two-times"):
    write(case, "base.jsonl", good)
    write(case, "cand.jsonl", good)
write("error-no-shared-task", "base.jsonl", passes(ids(12), []))
write("error-no-shared-task", "cand.jsonl", passes(["u%02d" % i for i in range(1, 13)], []))
write("error-no-score", "base.jsonl", good)
write("error-no-score", "cand.jsonl", [(task, None) for task in t])
write("error-two-versions", "base1.jsonl", passes(t, [], {"version": "v1"}))
write("error-two-versions", "base2.jsonl", passes(t, [], {"version": "v2"}))
write("error-two-versions", "cand.jsonl", good)
write("error-empty-file", "base.jsonl", good)
write("error-empty-file", "cand.jsonl", [])
write("error-score-out-of-range", "base.jsonl", good)
write("error-score-out-of-range", "cand.jsonl", [("t01", 1), ("t02", 7)])
write("error-control-version", "base.jsonl", passes(t, [], {"version": "v1"}))
write("error-control-version", "cand.jsonl", passes(t, t, {"version": "v2"}))
write("error-control-version", "control.jsonl", passes(t, [], {"version": "v3"}))
write("error-no-shared-task-control", "base.jsonl", passes(["u%02d" % i for i in range(1, 13)], []))
write("error-no-shared-task-control", "cand.jsonl", good)
write("error-no-shared-task-control", "control.jsonl", good[::-1])
# error-same-key-two-times: a JSON reader that takes the last value gives the task t02 a fail, and one
# that takes the first value gives it a pass. agentab must not select one (docs/adr/0004).
for case, content in (("error-not-json", '{"task": "t01", "score": 1}\nnot json\n'),
                      ("error-missing-field", '{"task": "t01", "score": 1}\n{"score": 1}\n'),
                      ("error-same-key-two-times", '{"task": "t01", "score": 1}\n{"task": "t02", "score": 1, "score": 0}\n')):
    write(case, "base.jsonl", good)
    with open(os.path.join(case, "cand.jsonl"), "w", encoding="utf-8", newline="\n") as f:
        f.write(content)

# Cases with logs of Inspect AI have one plain file or none. The test copies the logs.
write("inspect-and-plain", "cand.jsonl", passes(ids(4), span(1, 4)))
