#!/usr/bin/env python3
"""Check of the paired design on public agent results (tau2-bench, domain banking_knowledge).

Input: a folder with one gzip JSON index for each submission. Each index has, for each task and each
trial, the reward (0 or 1, checked by the benchmark), the cost of the agent, and the duration.
The script reads no conversation text.

Usage: python3 -I check.py FOLDER
"""
import glob
import gzip
import itertools
import json
import math
import os
import random
import statistics
import sys

Z = 1.959964


def load(path):
    raw = open(path, "rb").read()
    if raw[:2] == b"\x1f\x8b":
        raw = gzip.decompress(raw)
    doc = json.loads(raw.decode("utf-8"))
    info = doc["info"]
    runs = {}
    cost = {}
    dur = {}
    lost = 0
    for s in doc["simulation_index"]:
        if s.get("reward") is None:
            lost += 1
            continue
        runs.setdefault(s["task_id"], []).append(float(s["reward"]))
        if s.get("agent_cost"):
            cost.setdefault(s["task_id"], []).append(float(s["agent_cost"]))
        dur.setdefault(s["task_id"], []).append(float(s.get("duration") or 0.0))
    group = (info.get("git_commit", "")[:8], info["user_info"]["llm"], info.get("retrieval_config"), info.get("num_trials"))
    return {"runs": runs, "cost": cost, "dur": dur, "group": group, "agent": info["agent_info"]["llm"],
            "args": info["agent_info"].get("llm_args"), "lost": lost, "all": len(doc["simulation_index"])}


def ok_tasks(subs, names, need_runs=2):
    return sorted(t for t in set.intersection(*[set(subs[n]["runs"]) for n in names])
                  if all(len(subs[n]["runs"][t]) >= need_runs for n in names))


def noise_term(ra, rb, tasks):
    return mean([statistics.variance(ra[t]) / len(ra[t]) + statistics.variance(rb[t]) / len(rb[t]) for t in tasks])


def mean(xs):
    return statistics.fmean(xs)


def components(runs, tasks):
    """Mean, variance in a task (run to run), variance between tasks, share of tasks with mixed results."""
    means, within, mixed = [], [], 0
    for t in tasks:
        r = runs[t]
        means.append(mean(r))
        within.append(statistics.variance(r) if len(r) > 1 else 0.0)
        mixed += 1 if min(r) != max(r) else 0
    k = mean([len(runs[t]) for t in tasks])
    w = mean(within)
    between = max(0.0, statistics.variance(means) - w / k)
    return mean(means), w, between, mixed / len(tasks)


def discord(ra, rb, tasks, same):
    """Share of tasks where one run of A and one run of B give a different result."""
    out = []
    for t in tasks:
        a, b = ra[t], rb[t]
        if same:
            pairs = list(itertools.combinations(range(len(a)), 2))
            out.append(mean([1.0 if a[i] != a[j] else 0.0 for i, j in pairs]))
        else:
            out.append(mean([1.0 if x != y else 0.0 for x in a for y in b]))
    return mean(out)


def paired(ra, rb, tasks):
    d = [mean(rb[t]) - mean(ra[t]) for t in tasks]
    m = mean(d)
    se = statistics.stdev(d) / math.sqrt(len(d))
    return m, se


def need(v, delta):
    return 7.849 * v / (delta * delta) if delta else float("inf")


def main(folder):
    subs = {}
    for p in sorted(glob.glob(os.path.join(folder, "*.json.gz"))):
        name = os.path.basename(p).replace(".json.gz", "")
        try:
            subs[name] = load(p)
        except Exception as e:  # a file that is not an index
            print("skip", name, type(e).__name__)
    groups = {}
    for name, s in subs.items():
        groups.setdefault(s["group"], []).append(name)
    print("Submissions:", len(subs))
    for g, names in groups.items():
        print("\nGroup (harness commit, user simulator, retrieval, trials):", g)
        print("  %-34s %6s %6s %6s %8s %8s %8s %9s %8s" % ("version", "tasks", "lost", "pass", "in-task", "between", "mixed", "AA-diff", "cost"))
        for n in names:
            s = subs[n]
            tasks = ok_tasks(subs, [n])
            m, w, b, mixed = components(s["runs"], tasks)
            aa = discord(s["runs"], s["runs"], tasks, True)
            c = mean([mean(s["cost"][t]) for t in tasks if s["cost"].get(t)] or [0.0])
            print("  %-34s %6d %6d %5.1f%% %8.3f %8.3f %7.0f%% %8.0f%% %8.2f" % (n[:34], len(tasks), s["lost"], 100 * m, w, b, 100 * mixed, 100 * aa, c))
            s["stats"] = (m, w, b, aa)
        print("  (in-task: run to run variance. between: variance between tasks. mixed: tasks with pass and fail in 4 runs.")
        print("   AA-diff: share of tasks where two runs of the same version give a different result.)")

        print("\n  Version pairs in this group (B minus A, all tasks, all runs, interval with tasks as the unit):")
        print("  %-22s %-22s %7s %16s %7s %7s | tasks for 80%% power: %8s %8s %8s %8s" %
              ("A", "B", "diff", "95% interval", "AB-diff", "excess", "A/B 1run", "pair k=1", "pair k=4", "pair k=10"))
        for a, b in itertools.combinations(names, 2):
            sa, sb = subs[a], subs[b]
            tasks = ok_tasks(subs, [a, b])
            m, se = paired(sa["runs"], sb["runs"], tasks)
            ab = discord(sa["runs"], sb["runs"], tasks, False)
            pa, wa, _, _ = components(sa["runs"], tasks)
            pb, wb, _, _ = components(sb["runs"], tasks)
            aaa = discord(sa["runs"], sa["runs"], tasks, True)
            aab = discord(sb["runs"], sb["runs"], tasks, True)
            d = [mean(sb["runs"][t]) - mean(sa["runs"][t]) for t in tasks]
            vd = max(0.0, statistics.variance(d) - noise_term(sa["runs"], sb["runs"], tasks))
            v_unp = 2 * (pa * (1 - pa) + pb * (1 - pb))
            row = [need(v_unp, m), need(vd + wa + wb, m), need(vd + (wa + wb) / 4, m), need(vd + (wa + wb) / 10, m)]
            sig = "*" if abs(m) > Z * se else " "
            print("  %-22s %-22s %+6.1f%s [%+6.1f, %+6.1f] %6.0f%% %+6.0f%% | %29s %8s %8s %8s" %
                  (a.split("_")[0][:22], b.split("_")[0][:22], 100 * m, sig, 100 * (m - Z * se), 100 * (m + Z * se),
                   100 * ab, 100 * (ab - (aaa + aab) / 2), *["%d" % min(x, 999999) for x in row]))
        print("  (* the interval excludes zero. AB-diff: tasks where one run of A and one run of B differ.")
        print("   excess: AB-diff minus the mean AA-diff of the two versions.)")
    return subs, groups


def draw(rng, xs, k):
    return rng.sample(xs, k) if k <= len(xs) else [rng.choice(xs) for _ in range(k)]


def resample(subs, a, b, tasks, n, k, reps, rng, unpaired=False, same=False):
    """Share of repeats where the test finds a difference (two-sided 5%), and share with the wrong sign."""
    ra, rb = subs[a]["runs"], subs[b]["runs"]
    hit = wrong = 0
    truth = mean([mean(rb[t]) - mean(ra[t]) for t in tasks])
    for _ in range(reps):
        pick = [rng.choice(tasks) for _ in range(n)]
        if unpaired:
            xa, xb = [], []
            for t in pick:
                if rng.random() < 0.5:
                    xa.append(rng.choice(ra[t]))
                else:
                    xb.append(rng.choice(rb[t]))
            if len(xa) < 2 or len(xb) < 2:
                continue
            pa_, pb_ = mean(xa), mean(xb)
            se = math.sqrt(pa_ * (1 - pa_) / len(xa) + pb_ * (1 - pb_) / len(xb))
            est = pb_ - pa_
        else:
            d = []
            for t in pick:
                if same:
                    idx = rng.sample(range(len(ra[t])), 2 * k)
                    d.append(mean([ra[t][i] for i in idx[k:]]) - mean([ra[t][i] for i in idx[:k]]))
                else:
                    d.append(mean(draw(rng, rb[t], k)) - mean(draw(rng, ra[t], k)))
            est = mean(d)
            se = statistics.stdev(d) / math.sqrt(n)
        if se > 0 and abs(est) > Z * se:
            hit += 1
            if not same and est * truth < 0:
                wrong += 1
    return hit / reps, wrong / reps


def power_tables(subs, groups, pairs, reps=1500):
    rng = random.Random(11)
    for a, b in pairs:
        g = subs[a]["group"]
        if subs[b]["group"] != g:
            print("\nskip pair (different harness):", a, b)
            continue
        tasks = ok_tasks(subs, [a, b])
        truth, se = paired(subs[a]["runs"], subs[b]["runs"], tasks)
        print("\nPair %s -> %s | %d tasks | difference on all data %+.1f points (interval %+.1f to %+.1f)" %
              (a.split("_")[0], b.split("_")[0], len(tasks), 100 * truth, 100 * (truth - Z * se), 100 * (truth + Z * se)))
        print("  Exact values: difference %.6f, standard error %.6f, tasks %d" % (truth, se, len(tasks)))
        ca, cb = subs[a]["cost"], subs[b]["cost"]
        ct = [t for t in tasks if ca.get(t) and cb.get(t)]
        if len(ct) > 10:
            dc = [mean(cb[t]) - mean(ca[t]) for t in ct]
            base = mean([mean(ca[t]) for t in ct])
            mc, sc = mean(dc), statistics.stdev(dc) / math.sqrt(len(dc))
            print("  Cost for each task: %.2f -> %.2f | difference %+.0f%% (interval %+.0f%% to %+.0f%%)" %
                  (base, base + mc, 100 * mc / base, 100 * (mc - Z * sc) / base, 100 * (mc + Z * sc) / base))
        print("  Share of repeats where the test finds the difference, by number of real tasks:")
        print("  %-44s %s" % ("design", "".join("%8d" % n for n in (50, 100, 200, 400, 800, 1600))))
        for label, kw in (("A/B test, each task goes to one version, 1 run", dict(k=1, unpaired=True)),
                          ("same tasks for the two versions, 1 run each", dict(k=1)),
                          ("same tasks for the two versions, 2 runs each", dict(k=2)),
                          ("same tasks for the two versions, 4 runs each", dict(k=4))):
            cells = []
            for n in (50, 100, 200, 400, 800, 1600):
                p, w = resample(subs, a, b, tasks, n, kw["k"], reps, rng, unpaired=kw.get("unpaired", False))
                cells.append("%7.0f%%" % (100 * p))
            print("  %-44s %s" % (label, "".join(cells)))
    print("\nFalse alarm check: the same version against itself (disjoint runs), two-sided 5% test")
    print("  %-30s %s" % ("version", "".join("%8d" % n for n in (50, 100, 200, 400, 800, 1600))))
    for a in sorted(subs):
        tasks = ok_tasks(subs, [a], 4)
        if len(tasks) < 60:
            continue
        cells = []
        for n in (50, 100, 200, 400, 800, 1600):
            p, _ = resample(subs, a, a, tasks, n, 2, 600, rng, same=True)
            cells.append("%7.1f%%" % (100 * p))
        print("  %-30s %s" % (a.split("_")[0][:30], "".join(cells)))


if __name__ == "__main__":
    if len(sys.argv) < 2:
        sys.exit(__doc__)
    subs_, groups_ = main(sys.argv[1])
    if len(sys.argv) > 2:
        want = [tuple(x.split(",")) for x in sys.argv[2:]]
        power_tables(subs_, groups_, want)
