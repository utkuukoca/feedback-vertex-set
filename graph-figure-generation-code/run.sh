#!/usr/bin/env sh
# Author: Utku Koca (xkocaut00)
# Author: Mohamed Abdrabou (xabdram00)
#
# One-shot: benchmark -> figures. Run from anywhere: sh graph-figure-generation-code/run.sh
# Pass --skip-bench to only redraw the figures from the existing bench.txt.
set -e
cd "$(dirname "$0")"

if [ "$1" != "--skip-bench" ]; then
    echo "==> running benchmark (~15 s)"
    (cd .. && go test -run '^$' -bench '^BenchmarkFVS$' -benchmem -benchtime=50ms -count=1 -cpu=1) > bench.txt 2>&1
fi

if [ ! -x .venv/bin/python ]; then
    echo "==> creating Python environment"
    python3 -m venv .venv
    .venv/bin/pip install -q matplotlib numpy
fi

echo "==> drawing figures"
.venv/bin/python plot.py bench.txt figures
