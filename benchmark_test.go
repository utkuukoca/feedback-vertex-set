// Author: Utku Koca (xkocaut00)
// Author: Mohamed Abdrabou (xabdram00)

package main

import (
	"fmt"
	"math/rand"
	"testing"
)

const graphCount int = 112
const prefixSeed int = 2026

func benchmarkSolver(b *testing.B, name string, graph *Graph, weights []float64, solve func(*Graph, []float64) []int) {
	b.Run(name, func(b *testing.B) {
		var fvs []int

		b.ReportAllocs()
		b.ResetTimer()

		for b.Loop() {
			fvs = solve(graph, weights)
		}

		b.StopTimer()
		b.ReportMetric(float64(len(fvs)), "removed_vertices")
	})
}

// builds a random simple undirected graph with n vertices and m edges
func randomGraph(n, m int, seed int64) *Graph {
	rng := rand.New(rand.NewSource(seed))
	edges := make([][2]int, 0, m)
	seen := make(map[[2]int]bool, m)

	for len(edges) < m {
		u, v := rng.Intn(n), rng.Intn(n)
		edge := [2]int{min(u, v), max(u, v)} // ensures u < v to avoid duplicates
		if u != v /*prevent self loop*/ && !seen[edge] {
			seen[edge] = true
			edges = append(edges, edge)
		}
	}

	return NewGraph(n, edges)
}

func BenchmarkFVS(b *testing.B) {
	graphTypes := []struct {
		name string
		n /*vertices*/, m/*edges*/ int
	}{
		// testing over multiple graph types and sizes
		/*
		   sparse-size: sparse graphs with m = 3n
		   fixed-density-size: graphs with fixed density d = 0.5, m = d * n * (n-1) / 2
		   fixed-size-density: graphs with fixed size n = 512 and varying density d = m / (n * (n-1) / 2)
		*/
		// TODO: add tiny graph for demonstration
		{"sparse-size", 512, 1536},
		{"fixed-density-size", 512, 8176},
		{"fixed-size-density", 512, 2048},
		{"sparse-size", 128, 384},
		{"sparse-size", 256, 768},
		{"sparse-size", 1024, 3072},
		{"fixed-density-size", 128, 508},
		{"fixed-density-size", 256, 2040},
		{"fixed-density-size", 1024, 32736},
		{"fixed-size-density", 512, 1024},
		{"fixed-size-density", 512, 4096},
		{"fixed-size-density", 512, 16384},
	}

	println("description | ran (times) | time took (ns) | removed vertices | memory allocated (B) | memory/heap allocs")
	for i := range graphCount {
		setting := graphTypes[i%len(graphTypes)]
		seed := int64(prefixSeed + i/len(graphTypes))
		graph := randomGraph(setting.n, setting.m, seed)

		weights := make([]float64, setting.n)
		for v := range weights {
			weights[v] = 1 // fixed weight for simplicity
		}

		name := fmt.Sprintf("%s/n=%d/m=%d/seed=%d", setting.name, setting.n, setting.m, seed)
		benchmarkSolver(b, name+"/BBF", graph, weights, Feedback)
		benchmarkSolver(b, name+"/MGA", graph, weights, BeckerGeiger)
	}
}
