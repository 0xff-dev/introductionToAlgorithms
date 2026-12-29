package graph

import (
	"fmt"
	"sort"
)

type forest struct {
	F []map[byte]struct{}
}

func (f *forest) FindSet(a byte) int {
	for idx := 0; idx < len(f.F); idx++ {
		if _, ok := f.F[idx][a]; ok {
			return idx
		}
	}
	return -1
}

func (f *forest) Union(a, b byte) {
	aIdx, bIdx := f.FindSet(a), f.FindSet(b)
	if aIdx != bIdx {
		// union
		for k := range f.F[bIdx] {
			f.F[aIdx][k] = struct{}{}
		}

		tmpList := make([]map[byte]struct{}, 0)
		for i := 0; i < len(f.F); i++ {
			if i == bIdx {
				continue
			}
			tmpList = append(tmpList, f.F[i])
		}
		f.F = tmpList
	}
}

func (f *forest) AddTree(a byte) {
	f.F = append(f.F, map[byte]struct{}{
		a: {},
	})
}

// Edge is a weighted connection between two vertices.
type Edge struct {
	From, To byte
	Weight   int
}

func (e Edge) String() string {
	return fmt.Sprintf("edge: %c -- edge: %c -- weight: %d\n", e.From, e.To, e.Weight)
}

func initForest(edges []Edge) *forest {
	// first ,sort edges
	sort.Slice(edges, func(i, j int) bool {
		return edges[i].Weight < edges[j].Weight
	})

	f := &forest{F: []map[byte]struct{}{}}
	for _, e := range edges {
		if f.FindSet(e.From) == -1 {
			f.AddTree(e.From)
		}
		if f.FindSet(e.To) == -1 {
			f.AddTree(e.To)
		}
	}
	return f
}

// can use priority queue
func adjacentNodes(edges []Edge, visited map[byte]struct{}) map[byte]int {
	r := make(map[byte]int)
	for e := range visited {
		for _, item := range edges {
			if item.From == e {
				if _, ok := visited[item.To]; !ok {
					v, ok := r[item.To]
					if !ok || v > item.Weight {
						r[item.To] = item.Weight
					}
				}
			}
			if item.To == e {
				if _, ok := visited[item.From]; !ok {
					v, ok := r[item.From]
					if !ok || v > item.Weight {
						r[item.From] = item.Weight
					}
				}
			}
		}
	}
	return r
}

func minDist(nodes map[byte]int) (byte, int) {
	min, minNode := INF, byte(' ')
	for k, v := range nodes {
		if v < min {
			min, minNode = v, k
		}
	}
	return minNode, min
}

// kruskal algorithm
// Kruskal returns a minimum spanning forest and its total weight.
func Kruskal(edges []Edge) ([]Edge, int) {
	edges = append([]Edge(nil), edges...)
	f := initForest(edges)
	weight := 0
	newEdges := make([]Edge, 0)
	for _, e := range edges {
		sIdx, eIdx := f.FindSet(e.From), f.FindSet(e.To)
		if sIdx != eIdx {
			// union
			newEdges = append(newEdges, e)
			weight += e.Weight
			f.Union(e.From, e.To)
		}
	}
	return newEdges, weight
}

// prim algorithm
func prim(edges []Edge, nodeCount int) (map[byte]struct{}, int) {
	visited := make(map[byte]struct{})
	visited[edges[0].From] = struct{}{}
	count := 1
	r := 0
	for count < nodeCount {
		nodes := adjacentNodes(edges, visited)
		nodeByte, dist := minDist(nodes)
		r += dist
		visited[nodeByte] = struct{}{}
		count++
	}
	return visited, r
}
