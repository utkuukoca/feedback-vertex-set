# Author: Utku Koca (xkocaut00)
# Author: Mohamed Abdrabou (xabdram00)
#
# One-shot (Windows): benchmark -> figures.
#   powershell -ExecutionPolicy Bypass -File graph-figure-generation-code\run.ps1
# Add -SkipBench to only redraw the figures from the existing bench.txt.
param([switch]$SkipBench)
$ErrorActionPreference = "Stop"
Set-Location $PSScriptRoot

if (-not $SkipBench) {
    Write-Host "==> running benchmark (~15 s)"
    Push-Location ..
    go test -run '^$' -bench '^BenchmarkFVS$' -benchmem -benchtime=50ms -count=1 -cpu=1 2>&1 |
        Out-File -Encoding utf8 (Join-Path $PSScriptRoot "bench.txt")
    Pop-Location
}

if (-not (Test-Path .venv\Scripts\python.exe)) {
    Write-Host "==> creating Python environment"
    python -m venv .venv
    .venv\Scripts\pip install -q matplotlib numpy
}

Write-Host "==> drawing figures"
.venv\Scripts\python plot.py bench.txt figures
