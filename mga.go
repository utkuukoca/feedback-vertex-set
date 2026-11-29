// Author: Utku Koca (xkocaut00)
// Author: Mohamed Abdrabou (xabdram00)

// https://www.sciencedirect.com/science/article/pii/0004370295000046?via%3Dihub
// MGA ("modified greedy algorithm") of A. Becker and D. Geiger, "Optimization of
// Pearl's method of conditioning and greedy-like approximation algorithms for the
// vertex feedback set problem", Artificial Intelligence 83(1), 1996, pp. 167-188,
// Section 3.2. A 2-approximation for weighted undirected Feedback Vertex Set.
//
// Phase 1: repeatedly take the vertex with the smallest weight/degree ratio C,
//
//	delete it, delete vertices of degree <= 1, and for every edge that
//	disappears lower the weight of both endpoints by C.
//
// Phase 2: go through the chosen vertices in reverse order and drop redundant ones.
//
// Straightforward implementation: O(n*(n+m)) for phase 1 (linear scan for the
// minimum) and O(|F|*(n+m)) for phase 2. The paper reaches O(m + n log n) with a
// Fibonacci heap and union-find; that optimisation is not done here.
package main

import (
	"fmt"
	"math"
	"slices"
	"sort"
)

// mgaState carries all mutable state of the modified greedy algorithm.
type mgaState struct {
	g     *Graph
	alive []bool
	deg   []int
	w     []float64
	order []int // F' in insertion order
}

// newMGAState copies the weights and initialises degrees.
func newMGAState(g *Graph, weights []float64) *mgaState {
	n := g.n
	s := &mgaState{
		g:     g,
		alive: make([]bool, n),
		deg:   make([]int, n),
		w:     slices.Clone(weights),
	}
	for v := range n {
		s.alive[v] = true
		s.deg[v] = len(g.adj[v])
	}
	return s
}

// remove deletes v; each edge (v,u) that disappears lowers w[u] by c.
func (s *mgaState) remove(v int, c float64) {
	s.alive[v] = false
	for _, u := range s.g.adj[v] {
		if s.alive[u] {
			s.deg[u]--
			s.w[u] -= c
			if s.w[u] < 0 { // only floating-point noise can push it below 0
				s.w[u] = 0
			}
		}
	}
}

// clean deletes vertices of degree 0 or 1 until none is left.
func (s *mgaState) clean(c float64) {
	var stack []int
	for v := range s.g.n {
		if s.alive[v] && s.deg[v] <= 1 {
			stack = append(stack, v)
		}
	}
	for len(stack) > 0 {
		v := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if !s.alive[v] {
			continue
		}
		s.remove(v, c)
		for _, u := range s.g.adj[v] {
			if s.alive[u] && s.deg[u] <= 1 {
				stack = append(stack, u)
			}
		}
	}
}

// minRatioVertex returns the alive vertex with the smallest weight/degree ratio,
// or (-1, +Inf) if no vertex is alive.
func (s *mgaState) minRatioVertex() (int, float64) {
	best, c := -1, math.Inf(1)
	for v := range s.g.n {
		if s.alive[v] {
			if r := s.w[v] / float64(s.deg[v]); r < c {
				best, c = v, r
			}
		}
	}
	return best, c
}

// phase1 selects vertices into s.order until none remain alive.
// The very first cleanup has no ratio C yet, so it revises no weights.
func (s *mgaState) phase1() {
	s.clean(0)
	for {
		best, c := s.minRatioVertex()
		if best < 0 {
			break
		}
		s.order = append(s.order, best)
		s.remove(best, c) // its own edges disappear with weight C, too
		s.clean(c)
	}
}

// phase2 reverse-deletes redundant vertices, so that F becomes a minimal FVS
// of the original G. Returns the sorted FVS.
func (s *mgaState) phase2() []int {
	n := s.g.n
	inF := make([]bool, n)
	for _, v := range s.order {
		inF[v] = true
	}
	for i := len(s.order) - 1; i >= 0; i-- {
		v := s.order[i]
		inF[v] = false
		if !s.g.IsForest(inF) { // v was not redundant
			inF[v] = true
		}
	}
	var fvs []int
	for v := range n {
		if inF[v] {
			fvs = append(fvs, v)
		}
	}
	sort.Ints(fvs)
	return fvs
}

// weights must be non-negative (len == g.n).
func BeckerGeiger(g *Graph, weights []float64) []int {
	s := newMGAState(g, weights)
	s.phase1()
	return s.phase2()
}

// solveMGA builds a graph from 1-based edge labels (vertex count is derived from
// the edges), runs MGA with unit weights and prints the result 1-based.
func solveMGA(name string, edges [][2]int) {
	g := NewGraphFromLabels(edges)
	w := make([]float64, g.n)
	for i := range w {
		w[i] = 1
	}
	fvs := BeckerGeiger(g, w)
	for i := range fvs {
		fvs[i]++ // back to 1-based labels
	}
	fmt.Println(name, fvs)
}

func MGAmain() {
	g := NewSampleGraph()
	solveMGA("K4: ", g.K4())
	solveMGA("bowtie 1: ", g.Bowtie1())
	solveMGA("bowtie 2: ", g.Bowtie2())
}
