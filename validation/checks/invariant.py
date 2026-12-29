#!/usr/bin/env python3
"""The invariant on real results: all versions and all pairs of one data set.

Two types of comparison where the mean difference is 0 by construction:

  a version against itself   The runs of each task of one version are divided into two
                             parts at random. With an odd number of runs, the candidate
                             gets one run more.
  a real pair, exchanged     Two different versions that ran in the same conditions. On
                             each task, the two versions are exchanged with probability 1/2.

A lost run stays a lost run, so agentab gets the data as a user gives them. For each
comparison, the script writes two plain files and starts the agentab command one time.

Limit: over all comparisons of one type, agentab says `better` or `worse` in not more
than 6.0%. The count for the limit is the larger one: the verdict before the rule for
lost runs. The script also gives the final verdict, how frequently the interval does not
hold 0, and the rule of validation/tau2/unit_check.py on the same data (the difference
is more than 1.96 standard errors from 0), which is not a part of agentab.

GROUPS is a text file. Each line has the names of versions that ran in the same
conditions, with spaces between them. Pairs come only from versions of one line.

The exit code is 1 if a rate is above the limit.

Usage: python3 -I invariant.py NAME PLAIN_FOLDER GROUPS_FILE AGENTAB_BINARY WORK_FOLDER
"""
import concurrent.futures
import itertools
import json
import math
import os
import random
import subprocess
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
sys.dont_write_bytecode = True  # no cache folder next to the scripts
sys.path.insert(0, HERE)
import second  # noqa: E402

Z = 1.959964
COMPARISONS = 5000
PART = 250  # the comparisons of one line are made in parts of this size, each with its own seed
LIMIT = 6.0

# In a worker, for each version and each task: the entries of its runs (a score, or None
# for a lost run), the line of the plain format for each entry, and all lines of the task
# together with the mean of its scores.
DATA = {}
LINES = {}
WHOLE = {}
SETUP = {}
NO_TASK = ("", None)


def line(task, value):
    if value is None:
        return '{"task":%s,"lost":true}\n' % json.dumps(task)
    return '{"task":%s,"score":%s}\n' % (json.dumps(task), json.dumps(value))


def start(data, binary, work):
    """Runs one time in each worker."""
    DATA.update(data)
    SETUP.update(binary=binary, work=work)
    for version, tasks in data.items():
        LINES[version] = {task: [line(task, e) for e in entries] for task, entries in tasks.items()}
        WHOLE[version] = {task: ("".join(LINES[version][task]), mean_of(entries)) for task, entries in tasks.items()}


def mean_of(values):
    scores = [v for v in values if v is not None]
    return sum(scores) / len(scores) if scores else None


def normal_rule(diffs):
    """The rule of unit_check.py: the mean of the task differences is more than 1.96 standard errors from 0."""
    n = len(diffs)
    if n < 2:
        return False
    m = sum(diffs) / n
    sd = math.sqrt(sum((x - m) ** 2 for x in diffs) / (n - 1))
    return sd > 0 and abs(m) > Z * sd / math.sqrt(n)


def part(job):
    """One part of a line: the counts of its comparisons."""
    name, kind, a, b, index, count = job
    rng = random.Random("%s %s %s %s %d" % (name, kind, a, b, index))
    va = DATA[a]
    tasks = sorted(set(va) | set(DATA[b]))
    base_path = os.path.join(SETUP["work"], "b-%d.jsonl" % os.getpid())
    cand_path = os.path.join(SETUP["work"], "c-%d.jsonl" % os.getpid())
    out = {"verdict": 0, "before": 0, "interval": 0, "normal": 0}
    for _ in range(count):
        base, cand, diffs = [], [], []
        for task in tasks:
            if kind == "itself":
                entries, text = va[task], LINES[a][task]
                order = rng.sample(range(len(entries)), len(entries))
                half = len(entries) // 2
                base.extend([text[i] for i in order[:half]])
                cand.extend([text[i] for i in order[half:]])
                mx, my = mean_of([entries[i] for i in order[:half]]), mean_of([entries[i] for i in order[half:]])
            else:
                x, y = WHOLE[a].get(task, NO_TASK), WHOLE[b].get(task, NO_TASK)
                if rng.random() < 0.5:
                    x, y = y, x
                base.append(x[0])
                cand.append(y[0])
                mx, my = x[1], y[1]
            if mx is not None and my is not None:
                diffs.append(my - mx)
        out["normal"] += normal_rule(diffs)
        with open(base_path, "w", encoding="utf-8") as f:
            f.write("".join(base))
        with open(cand_path, "w", encoding="utf-8") as f:
            f.write("".join(cand))
        done = subprocess.run([SETUP["binary"], "compare", "--format", "json", "--baseline", base_path, "--candidate", cand_path],
                              capture_output=True, text=True, check=False, close_fds=False)
        if done.returncode not in (0, 1, 2):
            raise RuntimeError("agentab stopped with exit code %d: %s" % (done.returncode, done.stderr))
        got = json.loads(done.stdout)
        verdict = got["verdict"] in ("better", "worse")
        low, high = got["interval"]["low"], got["interval"]["high"]
        clear = low > 0 or high < 0
        # With no margin, the rule for lost runs changes only a verdict of better or worse.
        before = verdict or got["cause"] == "lost_runs"
        if before and not clear:
            # The output gives the ends of the interval to 6 decimal places. An end that
            # is nearer to 0 than 0.0000005 reads as 0, and the interval does not hold 0.
            if low != 0 and high != 0:
                raise RuntimeError("a verdict with an interval that holds 0: %s" % done.stdout)
            clear = True
        out["verdict"] += verdict
        out["before"] += before
        out["interval"] += clear
    os.remove(base_path)
    os.remove(cand_path)
    return out


def main(name, plain, groups_file, binary, work):
    versions = sorted(d for d in os.listdir(plain) if os.path.isdir(os.path.join(plain, d)))
    data = {v: second.slots(os.path.join(plain, v)) for v in versions}
    with open(groups_file, encoding="utf-8") as f:
        groups = [g.split() for g in f if g.strip() and not g.startswith("#")]
    pairs = [p for g in groups for p in itertools.combinations(sorted(g), 2)]
    os.makedirs(work, exist_ok=True)
    lines = [("itself", v, v) for v in versions] + [("exchanged", a, b) for a, b in pairs]
    jobs = [(name, kind, a, b, i, PART) for kind, a, b in lines for i in range(COMPARISONS // PART)]
    with concurrent.futures.ProcessPoolExecutor(max_workers=os.cpu_count() or 4, initializer=start, initargs=(data, binary, work)) as pool:
        results = list(pool.map(part, jobs, chunksize=1))
    counts = {}
    for job, result in zip(jobs, results):
        total = counts.setdefault(job[1:4], dict.fromkeys(result, 0))
        for key, value in result.items():
            total[key] += value

    def rates(c, n):
        return "%8.2f%% %8.2f%% %8.2f%% %8.2f%%" % tuple(100 * c[k] / n for k in ("before", "verdict", "interval", "normal"))

    def lost(v):
        return sum(1 for entries in data[v].values() for e in entries if e is None)

    def runs(v):
        counts_of = sorted({len(entries) for entries in data[v].values()})
        return "%d" % counts_of[0] if len(counts_of) == 1 else "%d-%d" % (counts_of[0], counts_of[-1])

    print("The invariant on real results: %s. The mean difference is 0 by construction. %d comparisons in each line." % (name, COMPARISONS))
    print("Columns: agentab says better or worse before the rule for lost runs (the limit is for this number), the final")
    print("verdict of agentab is better or worse, the interval does not hold 0, and a normal multiplier reports a difference.")
    ok = True
    width = max([len(a + " and " + b) for _, a, b in lines] + [len("all comparisons of a version against itself")])
    row = "  %-" + str(width) + "s %5s %5s %7s %s"
    for kind, title, text in (("itself", "A version against itself", "all comparisons of a version against itself"),
                              ("exchanged", "A real pair, exchanged", "all comparisons of a real pair, exchanged")):
        print()
        print(title)
        print(row % ("", "tasks", "runs", "lost", "%9s %9s %9s %9s" % ("before", "verdict", "interval", "normal")))
        total = {}
        n = 0
        for k, a, b in lines:
            if k != kind:
                continue
            c = counts[(k, a, b)]
            if kind == "itself":
                label, tasks, r, lo = a, len(data[a]), runs(a), "%d" % lost(a)
            else:
                label, tasks = a + " and " + b, len(set(data[a]) | set(data[b]))
                r, lo = runs(a) + "/" + runs(b), "%d/%d" % (lost(a), lost(b))
            print(row % (label, tasks, r, lo, rates(c, COMPARISONS)))
            for key, value in c.items():
                total[key] = total.get(key, 0) + value
            n += COMPARISONS
        if n == 0:
            print("  no comparison of this type")
            continue
        inside = 100 * total["before"] / n <= LIMIT
        ok = ok and inside
        print(row % (text, "", "", "", rates(total, n)) + "  " + ("inside the limit of %.1f%%" % LIMIT if inside else "ABOVE the limit of %.1f%%" % LIMIT))
        print("  (%d lines, %d comparisons. The exact test did not confirm %d of the %d intervals that do not hold 0.)" % (
            n // COMPARISONS, n, total["interval"] - total["before"], total["interval"]))
    return 0 if ok else 1


if __name__ == "__main__":
    if len(sys.argv) != 6:
        sys.exit(__doc__)
    sys.exit(main(sys.argv[1], sys.argv[2], sys.argv[3], os.path.abspath(sys.argv[4]), sys.argv[5]))
