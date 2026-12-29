#!/usr/bin/env python3
"""The real pairs of one data set: agentab against the second implementation, and what the verdicts are.

Part 1. For each pair of versions that ran in the same conditions, as a user gives them
(all tasks, all runs, lost runs included): `agentab compare` against second.py, which
does not use the code of agentab. The difference, the standard error, the two ends of
the interval, and the numbers of the two cases of the lost runs must agree to 5 decimal
places (the limit is 0.000002, because the JSON output has 6 decimal places). The
tasks that are used, the verdict, and the cause must be the same, with no margin and
with a margin of 5 points.

Part 2. Is the tool of use: the pairs in three groups by the size of the measured
difference, and the verdicts of each group. The line: on a data set with 100 tasks or
more and 2 runs or more for each task, half or more of the pairs with a measured
difference of 10 points or more get `better` or `worse`.

Part 3. Lost runs: how frequently the rule for lost runs changes a verdict to `not known`.

Part 4. Tasks that only one version has, and tasks with no score.

Part 5. What is missing: "the smallest change" of the pairs with `not known`, and the
number of tasks for a margin of 3 points.

Part 6. Each version against itself with the same files on the two sides: the verdict
must be `not known` with the cause `same_runs`.

Part 7. A pair with tasks that only one version has. A version that has lost runs is
written again with no line for a lost run, as a runner does that writes no result for a
run that failed. agentab must not use the tasks that this version then does not have,
it must count them, and its numbers must agree with second.py.

GROUPS is a text file. Each line has the names of versions that ran in the same
conditions, with spaces between them.

The exit code is 1 if a number of agentab differs from second.py, or if a rule of part
6 or part 7 does not hold. It is 2 if the data set is below the line of part 2.

Usage: python3 -I pairs.py NAME PLAIN_FOLDER GROUPS_FILE AGENTAB_BINARY WORK_FOLDER
"""
import itertools
import json
import os
import statistics
import subprocess
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
sys.dont_write_bytecode = True  # no cache folder next to the scripts
sys.path.insert(0, HERE)
import second  # noqa: E402

TOLERANCE = 2e-6
MARGIN = 5
LINE_TASKS, LINE_RUNS, LINE_SHARE = 100, 2, 0.5


def agentab(binary, baseline, candidate, margin=None):
    args = [binary, "compare", "--format", "json", "--baseline", *baseline, "--candidate", *candidate]
    if margin:
        args += ["--margin", str(margin)]
    done = subprocess.run(args, capture_output=True, text=True, check=False)
    if done.returncode not in (0, 1, 2):
        sys.exit("agentab stopped with exit code %d: %s" % (done.returncode, done.stderr))
    return json.loads(done.stdout)


def points(x):
    return "%+.1f" % (100 * x)


def differences(got, first, candidate, margin):
    """The names of the numbers of agentab that differ from second.py."""
    d, v, cause, _, lost = second.compare(first, candidate, margin / 100 if margin else None)
    wrong = []

    def number(name, a, b):
        if abs(a - b) > TOLERANCE:
            wrong.append(name)

    number("difference", got["difference"], d["mean"])
    number("standard error", got["standard_error"], d["se"])
    number("interval", got["interval"]["low"], d["low"])
    number("interval", got["interval"]["high"], d["high"])
    if got["tasks"]["used"] != d["tasks"] or got["tasks"]["with_a_difference"] != d["different"]:
        wrong.append("tasks")
    counts = (got["tasks"]["not_used_not_in_candidate"], got["tasks"]["not_used_only_in_candidate"], got["tasks"]["not_used_no_run_with_a_score"])
    if counts != (d["only_first"], d["only_candidate"], d["no_score"]):
        wrong.append("tasks not used")
    if v is None:
        wrong.append("the exact test is too large for second.py")
    elif got["verdict"] != v or got["cause"] != cause:
        wrong.append("verdict (second.py: %s%s)" % (v, ", " + cause if cause else ""))
    if (lost is None) != (got["lost_runs_counted"] is None):
        wrong.append("lost runs")
    elif lost:
        for name, (b, bv) in lost.items():
            c = got["lost_runs_counted"][name]
            number("lost runs " + name, c["difference"], b["mean"])
            number("lost runs " + name, c["interval"]["low"], b["low"])
            number("lost runs " + name, c["interval"]["high"], b["high"])
            if bv is not None and c["verdict"] != bv:
                wrong.append("lost runs " + name + " verdict")
    return sorted(set(wrong))


def spread(values, form):
    values = sorted(values)
    return "%s to %s (median %s)" % (form % values[0], form % values[-1], form % statistics.median_low(values))


def main(name, plain, groups_file, binary, work):
    versions = sorted(d for d in os.listdir(plain) if os.path.isdir(os.path.join(plain, d)))
    files = {v: second.files(os.path.join(plain, v)) for v in versions}
    data = {v: second.read(os.path.join(plain, v)) for v in versions}
    with open(groups_file, encoding="utf-8") as f:
        groups = [g.split() for g in f if g.strip() and not g.startswith("#")]
    pairs = [p for g in groups for p in itertools.combinations(sorted(g), 2)]
    width = max(len(a + " -> " + b) for a, b in pairs)
    bad = 0

    print("Part 1. %s: `agentab compare` against the second implementation (second.py), %d pairs" % (name, len(pairs)))
    print("  Each pair as a user gives it: all tasks, all runs, lost runs included. Differences and intervals in points.")
    print(("  %-" + str(width) + "s %5s %7s %7s %-16s %-30s %-13s %s") % (
        "baseline -> candidate", "tasks", "diff", "st.err", "95% interval", "verdict (cause)", "margin 5", "against second.py"))
    rows = []
    for a, b in pairs:
        got = agentab(binary, files[a], files[b])
        with_margin = agentab(binary, files[a], files[b], MARGIN)
        wrong = differences(got, data[a], data[b], None) + ["margin 5: " + w for w in differences(with_margin, data[a], data[b], MARGIN)]
        bad += 1 if wrong else 0
        before = second.compare(data[a], data[b])[3]
        rows.append({"a": a, "b": b, "got": got, "margin": with_margin, "before": before})
        verdict = got["verdict"] + (" (%s)" % got["cause"] if got["cause"] else "")
        print(("  %-" + str(width) + "s %5d %7s %7.2f %-16s %-30s %-13s %s") % (
            a + " -> " + b, got["tasks"]["used"], points(got["difference"]), 100 * got["standard_error"],
            "%s to %s" % (points(got["interval"]["low"]), points(got["interval"]["high"])), verdict, with_margin["verdict"],
            "the same" if not wrong else "DIFFERENT: " + ", ".join(wrong)))
    print("  Pairs: %d. Pairs with a number or a verdict that is different from second.py: %d." % (len(pairs), bad))

    print()
    print("Part 2. Is the tool of use: the verdicts by the size of the measured difference")
    print("  %-22s %5s | %-22s | %s" % ("measured difference", "pairs", "no margin", "with a margin of %d points" % MARGIN))
    print("  %-22s %5s | %-22s | %-16s %-14s %s" % ("", "", "better or worse", "better or worse", "not different", "not known (causes)"))
    large = found = 0
    for label, low, high in (("below 5 points", 0, 5), ("5 to 10 points", 5, 10), ("10 points or more", 10, 101)):
        group = [r for r in rows if low <= abs(100 * r["got"]["difference"]) < high]
        clear = sum(1 for r in group if r["got"]["verdict"] in ("better", "worse"))
        clear_margin = sum(1 for r in group if r["margin"]["verdict"] in ("better", "worse"))
        same = sum(1 for r in group if r["margin"]["verdict"] == "not different")
        causes = {}
        for r in group:
            if r["margin"]["verdict"] == "not known":
                causes[r["margin"]["cause"]] = causes.get(r["margin"]["cause"], 0) + 1
        text = "%d" % sum(causes.values()) + (" (%s)" % ", ".join("%s %d" % c for c in sorted(causes.items())) if causes else "")
        print("  %-22s %5d | %-22d | %-16d %-14d %s" % (label, len(group), clear, clear_margin, same, text))
        if low == 10:
            large, found = len(group), clear
    tasks = min(r["got"]["tasks"]["used"] for r in rows)
    runs = min(min(r["got"][side]["runs"]["max_for_each_task"] for side in ("baseline", "candidate")) for r in rows)
    below = False
    if large == 0:
        print("  The line: no pair has a measured difference of 10 points or more, so the line says nothing here.")
    else:
        share = found / large
        applies = tasks >= LINE_TASKS and runs >= LINE_RUNS
        below = applies and share < LINE_SHARE
        print("  The line: %d of the %d pairs with 10 points or more get better or worse (%.0f%%). %s" % (
            found, large, 100 * share,
            ("This is BELOW the line of 50%." if below else "This is at or above the line of 50%.") if applies else
            "The line does not apply to this data set: a pair uses fewer than %d tasks (the smallest number is %d). The number is given as information." % (LINE_TASKS, tasks)))
    print("  All pairs: better or worse for %d of %d with no margin." % (sum(1 for r in rows if r["got"]["verdict"] in ("better", "worse")), len(rows)))

    print()
    print("Part 3. Lost runs")
    with_lost = [r for r in rows if r["got"]["lost_runs_counted"]]
    clear = [r for r in with_lost if r["before"] in ("better", "worse")]
    changed = [r for r in clear if r["got"]["cause"] == "lost_runs"]
    print("  Pairs with a lost run in a shared task: %d of %d." % (len(with_lost), len(rows)))
    print("  The verdict before the rule for lost runs is better or worse in %d of them." % len(clear))
    print("  The rule changed the verdict to not known in %d of these %d." % (len(changed), len(clear)))
    for r in changed:
        c = r["got"]["lost_runs_counted"]
        print("    %s -> %s: %s before the rule, %d and %d lost runs, the difference is %s to %s points with the lost runs counted" % (
            r["a"], r["b"], r["before"], r["got"]["baseline"]["runs"]["lost"], r["got"]["candidate"]["runs"]["lost"],
            points(c["against_the_candidate"]["difference"]), points(c["for_the_candidate"]["difference"])))

    print()
    print("Part 4. Tasks that are not used")
    absent = [(r, r["got"]["tasks"]["not_used_not_in_candidate"] + r["got"]["tasks"]["not_used_only_in_candidate"]) for r in rows]
    print("  Pairs with a task that only one version has: %d of %d." % (sum(1 for _, n in absent if n), len(rows)))
    no_score = [r["got"]["tasks"]["not_used_no_run_with_a_score"] for r in rows]
    print("  Pairs with a shared task that has no run with a score in one version: %d of %d (the most in one pair: %d tasks)." % (
        sum(1 for n in no_score if n), len(rows), max(no_score)))

    print()
    print("Part 5. What is missing, for the pairs with the verdict not known (no margin)")
    smallest = [r["got"]["next"]["smallest_change"] for r in rows if r["got"]["next"] and r["got"]["next"]["smallest_change"]]
    if smallest:
        print("  The smallest change that the data can show, in points: %s, %d pairs." % (spread([100 * x for x in smallest], "%.1f"), len(smallest)))
    needed = []
    for r in rows:
        if r["got"]["verdict"] == "not known":
            n = agentab(binary, files[r["a"]], files[r["b"]], 3)["next"]
            if n and n["tasks"]:
                needed.append(n["tasks"])
    if needed:
        print("  The tasks necessary to show a change of 3 points (a margin of 3): %s, %d pairs." % (spread(needed, "%d"), len(needed)))
    if not smallest and not needed:
        print("  No pair has the verdict not known.")

    print()
    print("Part 6. Each version against itself, with the same files on the two sides")
    same_runs = 0
    for v in versions:
        got = agentab(binary, files[v], files[v])
        same_runs += got["verdict"] == "not known" and got["cause"] == "same_runs"
    print("  The verdict is not known with the cause same_runs for %d of %d versions." % (same_runs, len(versions)))
    bad += same_runs != len(versions)

    print()
    print("Part 7. A pair with tasks that only one version has: a version with no line for its lost runs")
    cases = 0
    for group in groups:
        for v in sorted(group):
            if not any(lost for _, lost in data[v].values()) or len(group) < 2:
                continue
            other = [x for x in sorted(group) if x != v][0]
            out = os.path.join(work, "no-lost-lines", v)
            os.makedirs(out, exist_ok=True)
            copies = []
            for path in files[v]:
                copy = os.path.join(out, os.path.basename(path))
                with open(path, encoding="utf-8") as f, open(copy, "w", encoding="utf-8") as g:
                    g.writelines(line for line in f if not json.loads(line).get("lost"))
                copies.append(copy)
            got = agentab(binary, files[other], copies)
            candidate = {task: (scores, 0) for task, (scores, _) in data[v].items() if scores}
            wrong = differences(got, data[other], candidate, None)
            only = got["tasks"]["not_used_not_in_candidate"]
            warned = any("are not in the candidate" in w for w in got["warnings"])
            cases += 1
            bad += 1 if wrong else 0
            print("  %s -> %s: %d tasks used, %d tasks only in the baseline, %s, %s" % (
                other, v, got["tasks"]["used"], only, "a warning for absent tasks" if warned else "no warning for absent tasks",
                "the same as second.py" if not wrong else "DIFFERENT: " + ", ".join(wrong)))
    if cases == 0:
        print("  No version of this data set has a lost run.")

    if bad:
        return 1
    return 2 if below else 0


if __name__ == "__main__":
    if len(sys.argv) != 6:
        sys.exit(__doc__)
    sys.exit(main(sys.argv[1], sys.argv[2], sys.argv[3], os.path.abspath(sys.argv[4]), sys.argv[5]))
