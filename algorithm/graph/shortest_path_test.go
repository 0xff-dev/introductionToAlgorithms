package graph

import "testing"

func initGraph() []Edge {
	r := make([]Edge, 0)
	r = append(r, Edge{'s', 't', 6})
	r = append(r, Edge{'s', 'y', 7})
	r = append(r, Edge{'t', 'x', 5})
	r = append(r, Edge{'t', 'z', -4})
	r = append(r, Edge{'t', 'y', 8})
	r = append(r, Edge{'y', 'x', -3})
	r = append(r, Edge{'y', 'z', 9})
	r = append(r, Edge{'x', 't', -2})
	r = append(r, Edge{'z', 'x', 7})
	r = append(r, Edge{'z', 's', 2})
	return r
}

func TestBellmanFord(t *testing.T) {
	r := initGraph()
	for char, want := range map[byte]int{'s': 0, 't': 2, 'z': -2, 'y': 7, 'x': 4} {
		found, res := BellmanFord(r, 's', char)
		if !found || res != want {
			t.Errorf("distance to %c = %d, reachable %t, want %d", char, res, found, want)
		}
	}
}

func TestBellmanFordReachability(t *testing.T) {
	edges := []Edge{{'a', 'b', -2}, {'b', 'a', 1}, {'s', 't', 5}}
	if reachable, _ := BellmanFord(edges, 's', 'b'); reachable {
		t.Fatal("an isolated negative cycle must remain unreachable")
	}
	if reachable, distance := BellmanFord(edges, 's', 't'); !reachable || distance != 5 {
		t.Fatalf("distance to t = %d, reachable %t, want 5", distance, reachable)
	}
	edges = append(edges, Edge{'s', 'a', 1})
	if found, _ := BellmanFord(edges, 's', 't'); found {
		t.Fatal("a reachable negative cycle must be reported")
	}
}

func initDijkstraGraph() []Edge {
	r := make([]Edge, 0)
	r = append(r, Edge{'s', 't', 10})
	r = append(r, Edge{'s', 'y', 5})
	r = append(r, Edge{'t', 'x', 1})
	r = append(r, Edge{'t', 'y', 2})
	r = append(r, Edge{'y', 't', 3})
	r = append(r, Edge{'y', 'x', 9})
	r = append(r, Edge{'y', 'z', 2})
	r = append(r, Edge{'x', 'z', 4})
	r = append(r, Edge{'z', 'x', 6})
	r = append(r, Edge{'z', 's', 7})
	return r
}

func TestDijkstra(t *testing.T) {
	graph := append(initDijkstraGraph(), Edge{'a', 'b', 2}, Edge{'s', 'w', 70_000})
	r := Dijkstra(graph, 's')
	for vertex, want := range map[byte]int{'s': 0, 't': 8, 'x': 9, 'y': 5, 'z': 7, 'w': 70_000} {
		if got, ok := r[vertex]; !ok || got != want {
			t.Errorf("distance to %c = %d, reachable %t, want %d", vertex, got, ok, want)
		}
	}
	if _, ok := r['a']; ok {
		t.Fatal("an isolated vertex must remain unreachable")
	}
}
