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

type Edge struct {
	From, To byte
	Weight   int
}

func (e Edge) String() string {
	return fmt.Sprintf("edge: %c -- edge: %c -- weight: %d\n", e.From, e.To, e.Weight)
}

func initForest(edges []Edge) *forest {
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

// 非连通图返回生成森林。
func Kruskal(edges []Edge) ([]Edge, int) {
	edges = append([]Edge(nil), edges...)
	f := initForest(edges)
	weight := 0
	newEdges := make([]Edge, 0)
	for _, e := range edges {
		sIdx, eIdx := f.FindSet(e.From), f.FindSet(e.To)
		if sIdx != eIdx {
			newEdges = append(newEdges, e)
			weight += e.Weight
			f.Union(e.From, e.To)
		}
	}
	return newEdges, weight
}

// vertexCount 包括孤立点。
func Prim(edges []Edge, start byte, vertexCount int) (int, bool) {
	if vertexCount == 0 {
		return 0, true
	}

	adjacent := make(map[byte][]Edge)
	for _, edge := range edges {
		adjacent[edge.From] = append(adjacent[edge.From], edge)
		adjacent[edge.To] = append(adjacent[edge.To], Edge{From: edge.To, To: edge.From, Weight: edge.Weight})
	}
	visited := make(map[byte]bool)
	candidates := map[byte]int{start: 0}
	total := 0
	for len(visited) < vertexCount {
		var nearest byte
		found := false
		for vertex, weight := range candidates {
			if !found || weight < candidates[nearest] {
				nearest = vertex
				found = true
			}
		}
		if !found {
			return 0, false
		}
		total += candidates[nearest]
		delete(candidates, nearest)
		visited[nearest] = true

		for _, edge := range adjacent[nearest] {
			if visited[edge.To] {
				continue
			}
			if weight, exists := candidates[edge.To]; !exists || edge.Weight < weight {
				candidates[edge.To] = edge.Weight
			}
		}
	}
	return total, true
}
