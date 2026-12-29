#!/usr/bin/env python3
"""Check `agentab compare` on the public results.

Part 1, the second implementation. For each pair of versions in check_output.txt, this
script converts the two versions to plain files (to_plain.py), runs `agentab compare`,
and compares the difference and the standard error with the line "Exact values" of
check_output.txt, to 5 decimal places. The reference (check.py) uses the tasks that have
two runs or more with a score in each of the two versions. The converter gets these
tasks as a filter, so the two sides use the same tasks.

Part 2, the pairs as a user gives them: all tasks and all runs, lost runs included.
Then all pairs of all versions in FOLDER, to show how frequently the rule for lost runs
changes a verdict to `not known`. Some of these pairs ran with different commits of the
benchmark, so their verdicts are not results about the versions. They are used only to
count the effect of the rule.

Part 3, the invariant on real results. Two types of comparison where the mean difference
is 0 by construction, as in unit_check.py:

  a version against itself   The runs of one version are divided into two parts at random.
  a real pair, exchanged     Two different versions. On each task, the two versions are
                             exchanged with probability 1/2.

For each comparison, the script starts the agentab command one time, on files that it writes.
Limit: over all comparisons of one type, agentab says `better` or `worse` in not more
than 6.0%. The column "normal multiplier" is the rule of unit_check.py (the difference
is more than 1.96 standard errors from 0) on the same data.

The exit code is 1 if a number is outside its limit. compare_check.sh compares the
output of this script with the recorded output, and fails if the exit code is not 0.

Usage: python3 -I compare_check.py FOLDER AGENTAB_BINARY WORK_FOLDER
"""
import concurrent.futures
import glob
import gzip
import itertools
import json
import math
import os
import random
import re
import statistics
import subprocess
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
sys.dont_write_bytecode = True  # no cache folder next to the scripts
sys.path.insert(0, HERE)
import to_plain  # noqa: E402

Z = 1.959964
RUNS = 4
COMPARISONS = 5000
LIMIT = 6.0

# The pairs of check_output.txt.
PAIRS = [
    ("claude-opus-4-8_sierra_2026-08-04", "claude-opus-5_sierra_2026-08-04"),
    ("claude-opus-4-7_sierra_2026-05-05", "claude-opus-4-8_sierra_2026-08-04"),
    ("gpt-5-5_sierra_2026-05-05", "gpt-5-6-sol_sierra_2026-08-04"),
    ("grok-4-fast_sierra_2026-05-05", "grok-4-1-fast_sierra_2026-05-05"),
    ("claude-opus-5_sierra_2026-08-04", "qwen3-8-max_sierra_2026-08-04"),
]
# The pairs of unit_check.py, for part 3.
EXCHANGED = PAIRS[:3] + [("gemini-2-5-pro_sierra_2026-05-05", "gemini-3-1-pro-preview_sierra_2026-05-05")]


def short(name):
    return name.split("_")[0]


def load(folder, name):
    """The scores of each task, without the lost runs."""
    raw = open(os.path.join(folder, name + ".json.gz"), "rb").read()
    doc = json.loads(gzip.decompress(raw).decode("utf-8"))
    runs = {}
    for s in doc["simulation_index"]:
        if s.get("reward") is not None:
            runs.setdefault(s["task_id"], []).append(float(s["reward"]))
    return runs


def reference():
    """The lines "Exact values" of check_output.txt, by the short names of the pair."""
    out = {}
    pair = None
    with open(os.path.join(HERE, "check_output.txt"), encoding="utf-8") as f:
        for line in f:
            m = re.match(r"^Pair (\S+) -> (\S+) ", line)
            if m:
                pair = (m.group(1), m.group(2))
            m = re.match(r"^\s+Exact values: difference (\S+), standard error (\S+), tasks (\d+)", line)
            if m and pair:
                out[pair] = (m.group(1), m.group(2), int(m.group(3)))
    return out


def agentab(binary, baseline, candidate):
    """Run the compare command and return its JSON output."""
    result = subprocess.run([binary, "compare", "--format", "json", "--baseline", *baseline, "--candidate", *candidate],
                            capture_output=True, text=True, check=False)
    if result.returncode not in (0, 1, 2):
        sys.exit("agentab stopped with exit code %d: %s" % (result.returncode, result.stderr))
    return json.loads(result.stdout)


def points(x):
    return "%+.1f" % (100 * x)


def part1(folder, binary, work):
    print("Part 1. The second implementation: agentab against the lines \"Exact values\" of check_output.txt")
    print("  (the tasks with two runs or more with a score in each of the two versions)")
    print("  %-34s %5s %12s %12s %12s %12s  %s" % ("pair", "tasks", "difference", "reference", "std error", "reference", "result"))
    ok = True
    ref = reference()
    for a, b in PAIRS:
        ra, rb = load(folder, a), load(folder, b)
        tasks = {t for t in ra if t in rb and len(ra[t]) >= 2 and len(rb[t]) >= 2}
        out = os.path.join(work, "same-tasks", short(a) + "--" + short(b))
        got = agentab(binary, to_plain.convert(os.path.join(folder, a + ".json.gz"), os.path.join(out, "baseline"), tasks),
                      to_plain.convert(os.path.join(folder, b + ".json.gz"), os.path.join(out, "candidate"), tasks))
        want = ref[(short(a), short(b))]
        same = ("%.5f" % got["difference"] == "%.5f" % float(want[0]) and "%.5f" % got["standard_error"] == "%.5f" % float(want[1])
                and got["tasks"]["used"] == want[2])
        ok = ok and same
        print("  %-34s %5d %12.6f %12s %12.6f %12s  %s" % (
            (short(a) + " -> " + short(b))[:34], got["tasks"]["used"], got["difference"], want[0], got["standard_error"], want[1],
            "the same to 5 decimal places" if same else "DIFFERENT"))
    return ok


def part2(folder, binary, work):
    print()
    print("Part 2. The pairs as a user gives them: all tasks and all runs, lost runs included")
    print("  %-34s %5s %-13s %-32s %s" % ("pair", "tasks", "verdict", "difference (95% interval)", "lost runs: against and for the candidate"))
    for a, b in PAIRS:
        out = os.path.join(work, "all-tasks")
        got = agentab(binary, to_plain.convert(os.path.join(folder, a + ".json.gz"), os.path.join(out, short(a))),
                      to_plain.convert(os.path.join(folder, b + ".json.gz"), os.path.join(out, short(b))))
        lost = "no lost run"
        if got["lost_runs_counted"]:
            c = got["lost_runs_counted"]
            lost = "%d and %d lost; %s (%s) and %s (%s)" % (
                got["baseline"]["runs"]["lost"], got["candidate"]["runs"]["lost"],
                points(c["against_the_candidate"]["difference"]), c["against_the_candidate"]["verdict"],
                points(c["for_the_candidate"]["difference"]), c["for_the_candidate"]["verdict"])
        cause = " (%s)" % got["cause"] if got["cause"] else ""
        print("  %-34s %5d %-13s %-32s %s" % (
            (short(a) + " -> " + short(b))[:34], got["tasks"]["used"], got["verdict"],
            "%s (%s to %s)" % (points(got["difference"]), points(got["interval"]["low"]), points(got["interval"]["high"])), lost + cause))


def all_pairs(folder, binary, work):
    names = sorted(os.path.basename(p)[:-len(".json.gz")] for p in glob.glob(os.path.join(folder, "*.json.gz")))
    out = os.path.join(work, "all-tasks")
    files = {n: to_plain.convert(os.path.join(folder, n + ".json.gz"), os.path.join(out, short(n))) for n in names}
    pairs = with_lost = clear = changed = verdicts = 0
    for a, b in itertools.combinations(names, 2):
        got = agentab(binary, files[a], files[b])
        pairs += 1
        verdicts += got["verdict"] in ("better", "worse")
        if got["lost_runs_counted"]:
            with_lost += 1
            clear += got["interval"]["low"] > 0 or got["interval"]["high"] < 0
            changed += got["cause"] == "lost_runs"
    print()
    print("  All pairs of the %d versions: %d pairs, the verdict is better or worse in %d" % (len(names), pairs, verdicts))
    print("  Pairs with a lost run in one of the two versions: %d" % with_lost)
    print("    the interval does not hold 0 in %d of them" % clear)
    print("    the rule for lost runs changed the verdict to not known in %d of these %d" % (changed, clear))


def write(path, scores):
    """One plain file: for each task, its scores."""
    with open(path, "w", encoding="utf-8") as f:
        for task, values in scores:
            for value in values:
                f.write('{"task": %s, "score": %d}\n' % (json.dumps(task), value))


def found(pairs):
    """The rule of unit_check.py: the mean of the task differences is more than 1.96 standard errors from 0."""
    diffs = [statistics.fmean(y) - statistics.fmean(x) for x, y in pairs]
    sd = statistics.stdev(diffs)
    return sd > 0 and abs(statistics.fmean(diffs)) > Z * sd / math.sqrt(len(diffs))


def rate(binary, folder, tasks, make, rng):
    """The share of comparisons with the verdict better or worse, and the same for the normal multiplier."""
    os.makedirs(folder, exist_ok=True)
    jobs = []
    normal = 0
    for i in range(COMPARISONS):
        pairs = make(rng)
        normal += found(pairs)
        base, cand = os.path.join(folder, "b%d.jsonl" % i), os.path.join(folder, "c%d.jsonl" % i)
        write(base, [(t, x) for t, (x, _) in zip(tasks, pairs)])
        write(cand, [(t, y) for t, (_, y) in zip(tasks, pairs)])
        jobs.append((base, cand))

    def one(job):
        got = agentab(binary, [job[0]], [job[1]])
        os.remove(job[0])
        os.remove(job[1])
        return got["verdict"] in ("better", "worse"), got["interval"]["low"] > 0 or got["interval"]["high"] < 0

    with concurrent.futures.ThreadPoolExecutor(max_workers=os.cpu_count() or 4) as pool:
        results = list(pool.map(one, jobs))
    return sum(v for v, _ in results), sum(i for _, i in results), normal


def part3(folder, binary, work):
    print()
    print("Part 3. The invariant on real results: the mean difference is 0 by construction, %d comparisons in each line" % COMPARISONS)
    print("  %-52s %5s %18s %18s" % ("comparison", "tasks", "agentab", "normal multiplier"))
    print("  %-52s %5s %18s %18s" % ("", "", "better or worse", "reports a difference"))
    rng = random.Random(11)
    totals = {"itself": [0, 0, 0], "exchanged": [0, 0, 0]}
    all_intervals = all_verdicts = 0
    for a, b in EXCHANGED:
        ra, rb = load(folder, a), load(folder, b)
        tasks = sorted(t for t in ra if t in rb and len(ra[t]) >= RUNS and len(rb[t]) >= RUNS)

        def itself(r, t=tasks, x=ra):
            out = []
            for task in t:
                s = r.sample(x[task], RUNS)
                out.append((s[:RUNS // 2], s[RUNS // 2:]))
            return out

        def exchanged(r, t=tasks, x=ra, y=rb):
            out = []
            for task in t:
                p = (r.sample(x[task], RUNS), r.sample(y[task], RUNS))
                out.append((p[1], p[0]) if r.random() < 0.5 else p)
            return out

        for kind, make, name in (("itself", itself, short(a) + " against itself"),
                                 ("exchanged", exchanged, short(a) + " and " + short(b) + ", exchanged")):
            verdicts, intervals, normal = rate(binary, os.path.join(work, "tmp"), tasks, make, rng)
            # The exact test can take a verdict away (docs/adr/0011). Nothing can add one.
            if verdicts > intervals:
                sys.exit("%s: %d verdicts and %d intervals that do not hold 0. A verdict needs such an interval" % (name, verdicts, intervals))
            all_intervals += intervals
            all_verdicts += verdicts
            totals[kind][0] += verdicts
            totals[kind][1] += normal
            totals[kind][2] += COMPARISONS
            print("  %-52s %5d %17.1f%% %17.1f%%" % (name[:52], len(tasks), 100 * verdicts / COMPARISONS, 100 * normal / COMPARISONS))
    ok = True
    print()
    for kind, text in (("itself", "all comparisons of a version against itself"), ("exchanged", "all comparisons of a real pair, exchanged")):
        verdicts, normal, n = totals[kind]
        share = 100 * verdicts / n
        inside = share <= LIMIT
        ok = ok and inside
        print("  %-52s %5s %17.1f%% %17.1f%%  %s" % (text, "", share, 100 * normal / n,
                                                     "inside the limit of %.1f%%" % LIMIT if inside else "ABOVE the limit of %.1f%%" % LIMIT))
    print("  the interval does not hold 0 in %d comparisons, and the exact test does not confirm %d of them" % (
        all_intervals, all_intervals - all_verdicts))
    return ok


def main(folder, binary, work):
    ok1 = part1(folder, binary, work)
    part2(folder, binary, work)
    all_pairs(folder, binary, work)
    ok3 = part3(folder, binary, work)
    return 0 if ok1 and ok3 else 1


if __name__ == "__main__":
    if len(sys.argv) != 4:
        sys.exit(__doc__)
    sys.exit(main(sys.argv[1], os.path.abspath(sys.argv[2]), sys.argv[3]))
