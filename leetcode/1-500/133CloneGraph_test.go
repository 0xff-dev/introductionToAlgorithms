package leetcode

import "testing"

func TestCloneGraph(t *testing.T) {
	if cloneGraph(nil) != nil {
		t.Fatal("a nil input should produce a nil graph")
	}

	first, second, third := &GraphNode{Val: 1}, &GraphNode{Val: 2}, &GraphNode{Val: 3}
	first.Neighbors = []*GraphNode{second, third}
	second.Neighbors = []*GraphNode{first, third}
	third.Neighbors = []*GraphNode{first, second}

	copies := make(map[*GraphNode]*GraphNode)
	originals := map[*GraphNode]bool{first: true, second: true, third: true}
	var check func(*GraphNode, *GraphNode)
	check = func(original, clone *GraphNode) {
		if previous, ok := copies[original]; ok {
			if clone != previous {
				t.Fatal("multiple input edges should reference the same cloned node")
			}
			return
		}
		if clone == nil || originals[clone] || clone.Val != original.Val || len(clone.Neighbors) != len(original.Neighbors) {
			t.Fatalf("node %d was not cloned correctly", original.Val)
		}
		copies[original] = clone
		for i, neighbor := range original.Neighbors {
			check(neighbor, clone.Neighbors[i])
		}
	}
	check(first, cloneGraph(first))
}
