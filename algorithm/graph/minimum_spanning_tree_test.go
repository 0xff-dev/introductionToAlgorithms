package graph

import "testing"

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
	edges, weight := Kruskal(tree())
	if len(edges) != 8 || weight != 37 {
		t.Fatalf("Kruskal = %d edges with weight %d, want 8 and 37", len(edges), weight)
	}
}

func TestPrim(t *testing.T) {
	for _, test := range []struct {
		name           string
		edges          []Edge
		start          byte
		vertices, want int
		connected      bool
	}{
		{"tree", tree(), 'e', 9, 37, true},
		{"large weight", []Edge{{'a', 'b', 70_000}}, 'b', 2, 70_000, true},
		{"parallel edges", []Edge{{'a', 'b', 4}, {'a', 'b', -2}, {'b', 'c', 1}}, 'a', 3, -1, true},
		{"disconnected", []Edge{{'a', 'b', 1}}, 'a', 3, 0, false},
		{"single vertex", nil, 'a', 1, 0, true},
		{"empty", nil, 0, 0, 0, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			weight, ok := Prim(test.edges, test.start, test.vertices)
			if weight != test.want || ok != test.connected {
				t.Fatalf("Prim = (%d, %t), want (%d, %t)", weight, ok, test.want, test.connected)
			}
		})
	}
}
