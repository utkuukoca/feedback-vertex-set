// Author: Utku Koca (xkocaut00)
// Author: Mohamed Abdrabou (xabdram00)

// https://web.archive.org/web/20261126163242/https://scispace.com/pdf/a-2-approximation-algorithm-for-the-undirected-feedback-5fkd1ukk22.pdf
// Bafna-Berman-Fujito (SIAM J. Discrete Math. 1999 Vol. 12, No. 3, pp. 289–297, 1999 Society for Industrial and Applied Mathematics)
// 2-approximation algorithm for the weighted undirected Feedback Vertex Set problem algorithm FEEDBACK (Fig. 3.1 of the paper)

// ==> Time complexity <==
// : n = number of vertices, m = number of edges, k = number of vertices tested during reverse deletion.
// worst-case time in terms of n alone: Θ(n^3)
// main loop: O(n * (n + m))
// reverse deletion: O(k * (m + n log n))

package main

import (
	"fmt"
	"math"
	"slices"
)

const eps = 1e-9 // tolerance value for treating a weight as zero, just for simplicity of the implementation

type bbfState struct {
	g     *Graph
	alive []bool // bool of vertices still in the working graph
	deg   []int  // connected neighbors count
	w     []float64
}

// takes a vertex (v) out of the working graph, and updates the degrees of the vertices that are still connected to it.
func (s *bbfState) remove(v int) {
	s.alive[v] = false
	for _, u := range s.g.adj[v] {
		if s.alive[u] {
			s.deg[u]-- // since v is not in the working graph anymore, we decrease its connected neighbors
		}
	}
}

/*
Cleanup(G):
While G contains a vertex of degree at most 1, remove it along with any incident edges.
(repeatedly delete vertices of degree <= 1 -isolated: 0 + no cycles: 1-)
*/
func (s *bbfState) cleanup() {
	for {
		var reChecks int = 0 // we need to recheck the graph after each removal, because there might be still vertices left behind (tests were involved to test this, if interested check git history with cleanup revision as commit msg)
		for v := range s.g.n {
			if !s.alive[v] || s.deg[v] > 1 {
				continue
			}
			s.remove(v)
			reChecks++
		}
		if reChecks == 0 {
			break
		}
	}
}

func (s *bbfState) semidisjointCycleNext(v, prev int) int {
	for _, u := range s.g.adj[v] {
		if s.alive[u] && u != prev {
			return u
		}
	}
	return -1
}

// follows degree-2 vertices starting at start (entered from prev).
func (s *bbfState) semidisjointCycleWalk(start, prev, origin int) ([]int, int) {
	var chain []int
	cur := start
	for s.deg[cur] == 2 && cur != origin {
		chain = append(chain, cur)
		prev, cur = cur, s.semidisjointCycleNext(cur, prev)
	}
	return chain, cur
}

/*
A semidisjoint cycle is a cycle where every vertex has degree 2, with at most one vertex exception (allowed to have +2).
It looks at maximal chains of degree-2 vertices:
a chain whose two ends attach to the same vertex x gives the cycle chain+x;
a chain that closes on itself is a pure cycle.
*/
func (s *bbfState) semidisjointCycle() []int {
	seen := make([]bool, s.g.n)
	for v := range s.g.n {
		if !s.alive[v] || s.deg[v] != 2 || seen[v] {
			continue
		}
		var nb []int
		for _, u := range s.g.adj[v] {
			if s.alive[u] {
				nb = append(nb, u)
			}
		}
		left, x1 := s.semidisjointCycleWalk(nb[0], v, v)
		if x1 == v { // whole component is a cycle of degree-2 vertices
			return append([]int{v}, left...)
		}
		right, x2 := s.semidisjointCycleWalk(nb[1], v, v)
		chain := append(append(left, v), right...)
		for _, c := range chain {
			seen[c] = true
		}
		if x1 == x2 {
			return append(chain, x1)
		}
	}
	return nil
}

// reverse deletion so that F becomes a minimal FVS of the original G
func (s *bbfState) reverseDelete(g *Graph, stack []int, inF []bool) {
	for len(stack) > 0 {
		u := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		inF[u] = false
		if !g.IsForest(inF) {
			inF[u] = true
		}
	}
}

// FEEDBACK algorithm, w must be non-negative (len n).
func Feedback(g *Graph, weights []float64) []int {
	s := &bbfState{
		g:     g,
		alive: make([]bool, g.n),
		deg:   make([]int, g.n),
		w:     slices.Clone(weights),
	}
	inF := make([]bool, g.n)
	var stack []int
	for v := range g.n {
		s.alive[v] = true
		s.deg[v] = len(g.adj[v])
	}
	for v := range g.n { // zero-weight vertices are taken for free
		if s.w[v] <= eps {
			inF[v] = true
			s.remove(v)
		}
	}
	s.cleanup()

	// Phase 1: local-ratio decomposition.
	for {
		anyAlive := false
		for v := range g.n {
			anyAlive = anyAlive || s.alive[v]
		}
		if !anyAlive {
			break
		}
		if c := s.semidisjointCycle(); c != nil {
			gamma := math.Inf(1) // uniform weight on the cycle
			for _, u := range c {
				gamma = math.Min(gamma, s.w[u])
			}
			for _, u := range c {
				s.w[u] -= gamma
			}
		} else { // clean graph without semidisjoint cycle: degree-proportional weight
			gamma := math.Inf(1)
			for u := range g.n {
				if s.alive[u] {
					gamma = math.Min(gamma, s.w[u]/float64(s.deg[u]-1))
				}
			}
			for u := range g.n {
				if s.alive[u] {
					s.w[u] -= gamma * float64(s.deg[u]-1)
				}
			}
		}
		var zero []int
		for u := range g.n {
			if s.alive[u] && s.w[u] <= eps {
				zero = append(zero, u)
			}
		}
		for _, u := range zero { // move to F and remember insertion order
			s.w[u] = 0
			inF[u] = true
			stack = append(stack, u)
			s.remove(u)
		}
		s.cleanup()
	}

	s.reverseDelete(g, stack, inF) // Phase 2: reverse deletion to make F minimal

	var fvs []int
	for v := range g.n {
		if inF[v] {
			fvs = append(fvs, v)
		}
	}

	return fvs
}

// solveBBF builds a graph from 1-based edge labels (vertex count is derived from
// the edges), runs FEEDBACK with unit weights and prints the result 1-based.
func solveBBF(name string, edges [][2]int) {
	g := NewGraphFromLabels(edges)
	w := make([]float64, g.n)
	for i := range w {
		w[i] = 1
	}
	fvs := Feedback(g, w)
	for i := range fvs {
		fvs[i]++ // back to 1-based labels
	}
	fmt.Println(name, fvs)
}

func BBFmain() {
	g := NewSampleGraph()
	solveBBF("K4: ", g.K4())
	solveBBF("bowtie 1: ", g.Bowtie1())
	solveBBF("bowtie 2: ", g.Bowtie2())
}
