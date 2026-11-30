# Graph Figure Generation

Plots for the experiments. The Go code in the repository root is **not modified**; this folder
only parses the output of `make bench`.

## Run

One command (benchmark + Python setup + figures), from the repository root:

```sh
sh graph-figure-generation-code/run.sh                                         # macOS / Linux
powershell -ExecutionPolicy Bypass -File graph-figure-generation-code\run.ps1  # Windows
```

Add `--skip-bench` (`-SkipBench` on Windows) to only redraw the figures from the existing
`bench.txt`.

Manual steps:

```sh
# 1) benchmark (from the repository root)
make bench > graph-figure-generation-code/bench.txt 2>&1 && cd graph-figure-generation-code

# 2) plots
python3 -m venv .venv && .venv/bin/pip install matplotlib numpy   # once
.venv/bin/python plot.py bench.txt figures
```

## Output (`figures/`, each as .png and .pdf)

| file | what it shows |
|---|---|
| `time` | log-log running time vs. n (or m) with fitted slope and the theoretical O(n·(n+m)) reference |
| `time_normalised` | time / (n·(n+m)); roughly flat ⇒ the bound holds |
| `memory` | cumulative bytes allocated per run (B/op) vs. size, with the O(n+m) live-space reference |
| `allocs` | heap allocations per run |
| `quality` | FVS size BBF vs. MGA on the same graph + ratio per graph class |
| `speedup` | median t_BBF / t_MGA per graph class |
| `exponents.md` | fitted log-log exponents (table for the documentation) |

Expected time exponents from O(n·(n+m)): sparse (m = 3n) → 2, fixed density (m ∝ n²) → 3,
fixed n with varying m → 1.

Note: `B/op` is the *total* memory allocated during one run, not peak memory. It grows faster
than O(n+m) on sparse graphs because `IsForest` allocates a fresh O(n) array on every call
during the reverse-deletion phase (≈|F| calls).
