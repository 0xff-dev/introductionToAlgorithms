package graph

import (
	"fmt"
	"testing"
)

func tree() []Edge {
	edges := make([]Edge, 0)
	edges = append(edges, Edge{'a', 'b', 4})
	edges = append(edges, Edge{'a', 'h', 8})
	edges = append(edges, Edge{'b', 'h', 11})
	edges = append(edges, Edge{'c', 'b', 8})
	edges = append(edges, Edge{'c', 'i', 2})
	edges = append(edges, Edge{'i', 'h', 7})
	edges = append(edges, Edge{'h', 'g', 1})
	edges = append(edges, Edge{'i', 'g', 6})
	edges = append(edges, Edge{'f', 'c', 4})
	edges = append(edges, Edge{'g', 'f', 2})
	edges = append(edges, Edge{'c', 'd', 7})
	edges = append(edges, Edge{'f', 'd', 14})
	edges = append(edges, Edge{'e', 'd', 9})
	edges = append(edges, Edge{'e', 'f', 10})
	return edges
}

func TestKruskal(t *testing.T) {
	edges := tree()
	e, w := Kruskal(edges)
	t.Log("weight: ", w)
	for _, item := range e {
		fmt.Print(item)
	}
}

func TestPrim(t *testing.T) {
	edges := tree()
	visited, r := prim(edges, 9)
	t.Log(r)
	for e := range visited {
		fmt.Print(string(e))
	}
}
