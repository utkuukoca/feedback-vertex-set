#!/usr/bin/env python3
# Author: Utku Koca (xkocaut00)
# Author: Mohamed Abdrabou (xabdram00)
#
# Parses the output of `make bench` (Go benchmark, code/ is left untouched)
# and draws the figures used in the documentation.
#
# usage: python plot.py [bench.txt] [out_dir]

import re
import sys
from collections import defaultdict
from pathlib import Path

import matplotlib
matplotlib.use("Agg")
import matplotlib.pyplot as plt
import numpy as np

SRC = Path(sys.argv[1] if len(sys.argv) > 1 else "bench.txt")
OUT = Path(sys.argv[2] if len(sys.argv) > 2 else "figures")
OUT.mkdir(parents=True, exist_ok=True)

ALGS = ["BBF", "MGA"]
COLOR = {"BBF": "#257de0", "MGA": "#f47230"}
MARKER = {"BBF": "o", "MGA": "s"}
TEXT, MUTED, GRID = "#191919", "#666666", "#e5e5e5"

plt.rcParams.update({
    "font.size": 10, "axes.edgecolor": MUTED, "axes.labelcolor": TEXT,
    "xtick.color": MUTED, "ytick.color": MUTED, "axes.grid": True,
    "grid.color": GRID, "grid.linewidth": 0.8, "axes.spines.top": False,
    "axes.spines.right": False, "legend.frameon": False, "savefig.dpi": 200,
    "savefig.bbox": "tight",
})

LINE = re.compile(
    r"BenchmarkFVS/(?P<type>[\w-]+)/n=(?P<n>\d+)/m=(?P<m>\d+)/seed=(?P<seed>\d+)/(?P<alg>\w+)\S*"
    r"\s+(?P<iters>\d+)\s+(?P<ns>[\d.]+) ns/op\s+(?P<rem>[\d.]+) removed_vertices"
    r"\s+(?P<bytes>[\d.]+) B/op\s+(?P<allocs>[\d.]+) allocs/op"
)

rows = []
for line in SRC.read_text().splitlines():
    if (mt := LINE.search(line)):
        d = mt.groupdict()
        rows.append({
            "type": d["type"], "n": int(d["n"]), "m": int(d["m"]), "seed": int(d["seed"]),
            "alg": d["alg"], "ns": float(d["ns"]), "rem": float(d["rem"]),
            "bytes": float(d["bytes"]), "allocs": float(d["allocs"]),
        })
if not rows:
    sys.exit(f"no benchmark lines found in {SRC}")
print(f"parsed {len(rows)} benchmark results from {SRC}")


def group(gtype, key, metric):
    """{alg: (xs, medians, mins, maxs)} aggregated over seeds."""
    acc = defaultdict(lambda: defaultdict(list))
    for r in rows:
        if r["type"] == gtype:
            acc[r["alg"]][r[key]].append(r[metric])
    out = {}
    for alg, by_x in acc.items():
        xs = sorted(by_x)
        vals = [np.array(by_x[x]) for x in xs]
        out[alg] = (np.array(xs), np.array([np.median(v) for v in vals]),
                    np.array([v.min() for v in vals]), np.array([v.max() for v in vals]))
    return out


def slope(xs, ys):
    k, _ = np.polyfit(np.log(xs), np.log(ys), 1)
    return k


summary = []


def loglog_panel(ax, gtype, key, metric, ylabel, xlabel, expected=None, scale=1.0):
    data = group(gtype, key, metric)
    for alg in ALGS:
        if alg not in data:
            continue
        xs, med, lo, hi = data[alg]
        k = slope(xs, med)
        summary.append((gtype, key, metric, alg, k, expected))
        ax.errorbar(xs, med / scale, yerr=[(med - lo) / scale, (hi - med) / scale],
                    color=COLOR[alg], marker=MARKER[alg], markersize=6, linewidth=2,
                    capsize=3, label=f"{alg}  (slope {k:.2f})")
    if expected is not None:
        # reference line with the theoretical slope, anchored at the first BBF point
        xs, med, *_ = data["BBF"]
        ref = med[0] / scale * (xs / xs[0]) ** expected
        ax.plot(xs, ref, linestyle="--", color=MUTED, linewidth=1.2,
                label=f"theory  O(x^{expected:g})")
    ax.set_xscale("log", base=2)
    ax.set_yscale("log")
    ax.set_xlabel(xlabel)
    ax.set_ylabel(ylabel)
    ax.legend(loc="upper left")


SETS = [
    ("sparse-size", "n", "Sparse graphs (m = 3n)", "vertices n", 2),
    ("fixed-density-size", "n", "Fixed density (d ≈ 0.06, m ∝ n²)", "vertices n", 3),
    ("fixed-size-density", "m", "Fixed size (n = 512), varying m", "edges m", 1),
]

# 1) running time - the main complexity check, O(n (n + m))
fig, axes = plt.subplots(1, 3, figsize=(15, 4.4))
for ax, (gtype, key, title, xl, exp) in zip(axes, SETS):
    loglog_panel(ax, gtype, key, "ns", "time per run [ms]", xl, expected=exp, scale=1e6)
    ax.set_title(title, color=TEXT, loc="left")
fig.suptitle("Running time vs. graph size (median over seeds, bars = min/max)",
             color=TEXT, x=0.01, ha="left", fontsize=12)
fig.savefig(OUT / "time.png"); fig.savefig(OUT / "time.pdf"); plt.close(fig)

# 2) memory
fig, axes = plt.subplots(1, 3, figsize=(15, 4.4))
# reference = O(n + m) live space; in these sets n + m grows like n^1, n^2, m^1
MEM_EXP = {"sparse-size": 1, "fixed-density-size": 2, "fixed-size-density": 1}
for ax, (gtype, key, title, xl, _) in zip(axes, SETS):
    loglog_panel(ax, gtype, key, "bytes", "total allocated per run [KiB]", xl,
                 expected=MEM_EXP[gtype], scale=1024)
    ax.set_title(title, color=TEXT, loc="left")
fig.suptitle("Cumulative memory allocated (B/op) vs. graph size — dashed = O(n + m) live-space bound",
             color=TEXT, x=0.01, ha="left", fontsize=12)
fig.savefig(OUT / "memory.png"); fig.savefig(OUT / "memory.pdf"); plt.close(fig)

# 3) heap allocations
fig, axes = plt.subplots(1, 3, figsize=(15, 4.4))
for ax, (gtype, key, title, xl, _) in zip(axes, SETS):
    loglog_panel(ax, gtype, key, "allocs", "heap allocations per run", xl)
    ax.set_title(title, color=TEXT, loc="left")
fig.suptitle("Heap allocations vs. graph size", color=TEXT, x=0.01, ha="left", fontsize=12)
fig.savefig(OUT / "allocs.png"); fig.savefig(OUT / "allocs.pdf"); plt.close(fig)

# 4) normalised time: t / (n (n + m)) should stay roughly flat if the bound is tight
fig, axes = plt.subplots(1, 3, figsize=(15, 4.4))
for ax, (gtype, key, title, xl, _) in zip(axes, SETS):
    acc = defaultdict(lambda: defaultdict(list))
    for r in rows:
        if r["type"] == gtype:
            acc[r["alg"]][r[key]].append(r["ns"] / (r["n"] * (r["n"] + r["m"])))
    for alg in ALGS:
        xs = sorted(acc[alg])
        ax.plot(xs, [np.median(acc[alg][x]) for x in xs], color=COLOR[alg],
                marker=MARKER[alg], markersize=6, linewidth=2, label=alg)
    ax.set_xscale("log", base=2)
    ax.set_ylim(bottom=0)
    ax.set_xlabel(xl)
    ax.set_ylabel("time / (n·(n+m))  [ns]")
    ax.set_title(title, color=TEXT, loc="left")
    ax.legend(loc="lower right")
fig.suptitle("Running time normalised by the theoretical bound O(n·(n+m)) — flat = bound holds",
             color=TEXT, x=0.01, ha="left", fontsize=12)
fig.savefig(OUT / "time_normalised.png"); fig.savefig(OUT / "time_normalised.pdf"); plt.close(fig)

# 5) solution quality: size of the FVS, MGA vs BBF on the same graph
pairs = defaultdict(dict)
for r in rows:
    pairs[(r["type"], r["n"], r["m"], r["seed"])][r["alg"]] = r["rem"]
fig, (ax1, ax2) = plt.subplots(1, 2, figsize=(13, 4.8))
lim = 0
for (gtype, *_), title, mk in zip(SETS, [s[2] for s in SETS], ["o", "s", "^"]):
    pts = [(v["BBF"], v["MGA"]) for k, v in pairs.items() if k[0] == gtype and len(v) == 2]
    b, g = np.array(pts).T
    lim = max(lim, b.max(), g.max())
    ax1.scatter(b, g, s=36, marker=mk, label=title, alpha=0.85,
                color=["#257de0", "#f47230", "#00b894"][[s[0] for s in SETS].index(gtype)],
                edgecolors="white", linewidths=0.8)
ax1.plot([0, lim * 1.05], [0, lim * 1.05], "--", color=MUTED, linewidth=1.2, label="equal size")
ax1.set_xlabel("|FVS| found by BBF")
ax1.set_ylabel("|FVS| found by MGA")
ax1.set_title("FVS size per graph", color=TEXT, loc="left")
ax1.legend(loc="upper left", fontsize=8)

ratios = defaultdict(list)
for (gtype, n, m, _), v in pairs.items():
    if len(v) == 2 and v["BBF"] > 0:
        ratios[(gtype, n, m)].append(v["MGA"] / v["BBF"])
keys = sorted(ratios, key=lambda k: ([s[0] for s in SETS].index(k[0]), k[2]))
SHORT = {"sparse-size": "sparse", "fixed-density-size": "density", "fixed-size-density": "n=512"}
labels = [f"{SHORT[k[0]]} n={k[1]}" if k[0] != "fixed-size-density" else f"n=512 m={k[2]}" for k in keys]
ax2.boxplot([ratios[k] for k in keys], widths=0.5, patch_artist=True,
            boxprops=dict(facecolor="#f4723033", edgecolor=COLOR["MGA"]),
            medianprops=dict(color=COLOR["MGA"], linewidth=2),
            whiskerprops=dict(color=MUTED), capprops=dict(color=MUTED),
            flierprops=dict(markeredgecolor=MUTED))
ax2.set_xticks(range(1, len(keys) + 1))
ax2.set_xticklabels(labels, fontsize=8, rotation=45, ha="right")
ax2.axhline(1, linestyle="--", color=MUTED, linewidth=1.2)
ax2.set_ylabel("|FVS_MGA| / |FVS_BBF|")
ax2.set_title("Size ratio (< 1 → MGA smaller)", color=TEXT, loc="left")
fig.suptitle("Solution quality", color=TEXT, x=0.01, ha="left", fontsize=12)
fig.savefig(OUT / "quality.png"); fig.savefig(OUT / "quality.pdf"); plt.close(fig)

# 6) speed-up of MGA over BBF
fig, ax = plt.subplots(figsize=(7, 4.4))
times = defaultdict(dict)
for r in rows:
    times[(r["type"], r["n"], r["m"], r["seed"])][r["alg"]] = r["ns"]
sp = defaultdict(list)
for (gtype, n, m, _), v in times.items():
    if len(v) == 2:
        sp[(gtype, n, m)].append(v["BBF"] / v["MGA"])
ax.bar(range(len(keys)), [np.median(sp[k]) for k in keys], color=COLOR["MGA"], width=0.6)
ax.set_xticks(range(len(keys)))
ax.set_xticklabels(labels, fontsize=8, rotation=45, ha="right")
ax.axhline(1, color=MUTED, linewidth=1)
ax.set_ylabel("t_BBF / t_MGA (median)")
ax.set_title("Speed-up of MGA over BBF (> 1 → MGA faster)", color=TEXT, loc="left")
fig.savefig(OUT / "speedup.png"); fig.savefig(OUT / "speedup.pdf"); plt.close(fig)

# summary table (markdown) with fitted exponents
lines = ["| graph type | x | metric | algorithm | fitted exponent | expected |",
         "|---|---|---|---|---|---|"]
for gtype, key, metric, alg, k, exp in summary:
    lines.append(f"| {gtype} | {key} | {metric} | {alg} | {k:.2f} | {'' if exp is None else exp} |")
(OUT / "exponents.md").write_text("\n".join(lines) + "\n")
print("\n".join(lines))
print(f"figures written to {OUT}/")
