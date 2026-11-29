// Author: Utku Koca (xkocaut00)
// Author: Mohamed Abdrabou (xabdram00)

package main

type Graph struct {
	n     int
	adj   [][]int
	edges [][2]int
}

// init a simple graph
func NewGraph(n int, edges [][2]int) *Graph {
	g := &Graph{
		n:   n,
		adj: make([][]int, n),
	}
	seen := map[[2]int]bool{}
	for _, e := range edges {
		u, v := e[0], e[1]
		if u == v {
			continue
		}
		if u > v {
			u, v = v, u
		}
		if seen[[2]int{u, v}] {
			continue
		}
		seen[[2]int{u, v}] = true
		g.edges = append(g.edges, [2]int{u, v})
		g.adj[u] = append(g.adj[u], v)
		g.adj[v] = append(g.adj[v], u)
	}
	return g
}

// builds a graph from edges with 1-based vertex labels
// vertex count (n) is the largest label that appears
func NewGraphFromLabels(edges [][2]int) *Graph {
	n := 0
	shifted := make([][2]int, len(edges))
	for i, e := range edges {
		if e[0] > n {
			n = e[0]
		}
		if e[1] > n {
			n = e[1]
		}
		shifted[i] = [2]int{e[0] - 1, e[1] - 1} // internal labels start at 0
	}
	return NewGraph(n, shifted)
}

func (g *Graph) IsForest(removed []bool) bool {
	p := make([]int, g.n)
	for i := range p {
		p[i] = i
	}
	for _, e := range g.edges {
		if removed[e[0]] || removed[e[1]] {
			continue
		}
		a, b := find(p, e[0]), find(p, e[1])
		if a == b {
			return false
		}
		p[a] = b
	}
	return true
}

func find(p []int, x int) int {
	for p[x] != x {
		p[x] = p[p[x]]
		x = p[x]
	}
	return x
}

type sampleGraph [][2]int

func NewSampleGraph() sampleGraph {
	return sampleGraph{}
}

// complete (connected) graph on 4 vertices
func (sg sampleGraph) K4() sampleGraph {
	return sampleGraph{{1, 2}, {1, 3}, {1, 4}, {2, 3}, {2, 4}, {3, 4}}
}

// two triangles sharing one vertex {1}
func (sg sampleGraph) Bowtie1() sampleGraph {
	return sampleGraph{{1, 2}, {2, 3}, {3, 1}, {1, 4}, {4, 5}, {5, 1}}
}

// two triangles sharing one vertex {3}
func (sg sampleGraph) Bowtie2() sampleGraph {
	return sampleGraph{{1, 2}, {2, 3}, {3, 1}, {3, 4}, {4, 5}, {5, 3}}
}
