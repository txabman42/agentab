#!/usr/bin/env python3
"""The noise report of agentab against a second calculation, for each version of one data set.

For each version in PLAIN_FOLDER, this script runs `agentab noise --format json` on the
plain files of the version and calculates the same numbers again with second.py, which
does not use the code of agentab: the tasks that are used, the mean score, the mean
difference between two runs of a task, the number of tasks with different scores, "one
run against one run" (the share with 3 points or more, and the size for 95%), and the
smallest change in the best case.

Limit: the numbers agree to 5 decimal places (the limit is 0.000002, because the JSON
output has 6 decimal places), and the counts are the same.

The exit code is 1 if a number differs.

Usage: python3 -I noise.py NAME PLAIN_FOLDER AGENTAB_BINARY
"""
import json
import os
import subprocess
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
sys.dont_write_bytecode = True  # no cache folder next to the scripts
sys.path.insert(0, HERE)
import second  # noqa: E402

TOLERANCE = 2e-6


def main(name, plain, binary):
    versions = sorted(d for d in os.listdir(plain) if os.path.isdir(os.path.join(plain, d)))
    width = max(len(v) for v in versions)
    print("The noise report of agentab against the second calculation (second.py): %s. Percent and points." % name)
    print(("  %-" + str(width) + "s %5s %5s %7s %7s %7s %7s %7s %9s  %s") % (
        "version", "tasks", "lost", "score", "differ", "mixed", ">=3", "95%", "smallest", "against second.py"))
    bad = 0
    for v in versions:
        folder = os.path.join(plain, v)
        files = second.files(folder)
        done = subprocess.run([binary, "noise", "--format", "json", *files], capture_output=True, text=True, check=False)
        if done.returncode != 0:
            print(("  %-" + str(width) + "s agentab gave exit code %d: %s") % (v, done.returncode, done.stderr.strip()))
            bad += 1
            continue
        got = json.loads(done.stdout)
        # agentab uses the tasks that are in all files and have two runs or more with a score.
        entries = second.slots(folder)
        version = {task: ([x for x in e if x is not None], 0) for task, e in entries.items() if len(e) == len(files)}
        want = second.noise(version)
        lost = sum(1 for e in entries.values() for x in e if x is None)
        wrong = []

        def number(label, a, b):
            if abs(a - b) > TOLERANCE:
                wrong.append(label)

        if got["tasks"]["used"] != want["tasks"]:
            wrong.append("tasks")
        if got["runs"]["lost"] != lost:
            wrong.append("lost")
        number("score", got["mean_score"], want["mean_score"])
        two = got["two_runs_of_a_task"]
        number("differ", two["mean_difference"], want["mean_difference"])
        if two["tasks_with_different_scores"] != want["mixed"]:
            wrong.append("mixed")
        if got["enough_variation"] != want["enough"]:
            wrong.append("enough variation")
        share3 = size95 = smallest = float("nan")
        if want["enough"] and got["enough_variation"]:
            one = got["one_run_against_one_run"]
            share3, size95, smallest = one["share_3_points_or_more"], one["size_95"], got["smallest_change"]["runs_in_files"]
            number(">=3", share3, want["share3"])
            number("95%", size95, want["size95"])
            number("smallest", smallest, want["smallest_change"])
        bad += 1 if wrong else 0
        print(("  %-" + str(width) + "s %5d %5d %7.2f %7.2f %7.2f %7.2f %7.2f %9.2f  %s") % (
            v, got["tasks"]["used"], lost, 100 * got["mean_score"], 100 * two["mean_difference"],
            100 * two["tasks_with_different_scores"] / got["tasks"]["used"], 100 * share3, 100 * size95, 100 * smallest,
            "the same" if not wrong else "DIFFERENT: " + ", ".join(wrong)))
    print("Versions: %d. Versions with a number that is different from second.py: %d." % (len(versions), bad))
    return 1 if bad else 0


if __name__ == "__main__":
    if len(sys.argv) != 4:
        sys.exit(__doc__)
    sys.exit(main(sys.argv[1], sys.argv[2], os.path.abspath(sys.argv[3])))
