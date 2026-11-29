# Feedback Vertex Set \[FVS\] Problem

This project implements two approximation algorithms to compare for the Feedback Vertex Set (FVS) problem, for weighted simple undirected graphs:
1. Bafna, Berman, and Fujito \[BBF\] paper: "[A 2-Approximation Algorithm for the Undirected Feedback Vertex Set Problem](https://web.archive.org/web/20261126163242/https://scispace.com/pdf/a-2-approximation-algorithm-for-the-undirected-feedback-5fkd1ukk22.pdf)".
2. Becker, and Geiger \[MGA\] paper: "[Optimization of Pearl's method of conditioning and greedy-like approximation algorithms for the vertex feedback set problem](https://www.sciencedirect.com/science/article/pii/0004370295000046?via%3Dihub)".

For:
- Graph Algorithm \[GALe\] course: Topic 02 - Comparison - Feedback Vertex Set Problem, at Brno University of Technology \[VUT\]/\[BUT\], Faculty of Information Technology \[FIT\].

By:
- Mohamed Abdrabou (xabdram00) \<<xabdram00@stud.fit.vut.cz>\>
- Utku Koca (xkocaut00) \<<xkocaut00@stud.fit.vut.cz>\>

Supervisor:
- Ing. Zbyněk Křivka, Ph.D. \<<krivka@fit.vut.cz>\>

Important notice:

- _Please note, this file is only the readme file for the code. For the project documentation as a whole as required by the project requirements on Moodle, please check `xkocaut00.pdf` outside this directory._

## Perquisites

- [GO](https://go.dev/) (tested with versions 1.24.3 & 1.26.0)
- [Make](https://www.gnu.org/software/make/manual/make.html) (optional)

All the commands mentioned here will have two versions, a version with Make (if you have it installed), and the other version with no Make required (typically just the GO command).

## Guide for the Project Specification

1. [Run](#run)
2. [Run benchmark](#benchmarkingexperiment)

You don't really need to build it.

## Run

If you have Make, just run: `make run`. Otherwise, run: `go run .`.

This will run the two algorithms over three graphs.

Graphs:
- K4 => a graph 4 connected vertices.
- bowtie 1 & 2 => a graph with two triangles that share exactly one vertex.

Expected output:

```plain
1) BBF:
K4:  [1 2]
bowtie 1:  [1]
bowtie 2:  [3]
2) MGA:
K4:  [1 2]
bowtie 1:  [1]
bowtie 2:  [3]
Now run the benchmarks (check the readme)
```

This shows the removed vertices per each graph.

Then move on to the benchmarking.

## Benchmarking/Experiment

Benchmarking will run over 112 random graphs, of the following types:
1. Sparse size: sparse graphs with edges = 3 times the vertices.
2. Fixed density size: graphs with fixed density.
3. Fixed size density: graphs with fixed size and varying density.

And it will have metrics for each graph type and algorithm, such as:
- how many times it ran,
- time took to run it,
- how many vertices were removed,
- heap allocations,
- memory usage

Run: `make bench` or `go test -run '^$$' -bench '^BenchmarkFVS$$' -benchmem -benchtime=50ms -count=1 -cpu=1`.

### Expected output

```plain
description | ran (times) | time took (ns) | removed vertices | memory allocated (B) | memory/heap allocs
goos: windows
goarch: amd64
pkg: github.com/xabdram00/gale--fvs
cpu: ..
BenchmarkFVS/sparse-size/n=512/m=1536/seed=2026/BBF                   22           2366027 ns/op               187.0 removed_vertices    1249888 B/op      29556 allocs/op
BenchmarkFVS/sparse-size/n=512/m=1536/seed=2026/MGA                   62           1062845 ns/op               189.0 removed_vertices     834616 B/op        394 allocs/op
...
PASS
ok      github.com/xabdram00/gale--fvs  14.280s
```

### Explanation

In the expected output above, you can notice the sparse size graph (`sparse-size`) with 512 vertices (`n=512`) & 1536 edges (`m=1536`):
- For the `BBF` algorithm: it ran `22` times in `~2ms` (`2366027 ns/op`) removing `187` vertices for `~1.2mb` of RAM usage (`1249888 B/op`),
- while the `MGA` algorithm ran `62` times in `~1ms` (`1062845 ns/op`) removing `189` vertices for `~0.8mb` of RAM usage (`834616 B/op`).

We can definitely notice that MGA is much faster and less memory usage (55% less time and allocated 33% fewer bytes) than the BBF for sparse graphs.

## Building

`make build` or `mkdir -p ./dist/ && rm -rf ./dist/ && go build -v -o fvs .` (you will need to adjust the output file in the go command to fvs.exe -`fvs`=>`fvs.exe`- on Windows).

_you might also need to adjust `rm`=>`del` on windows if you're not using the new Windows Terminal or pwsh -or just dismiss the whole mkdir & rm entirely on windows-_.
