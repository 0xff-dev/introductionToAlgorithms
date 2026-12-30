package datastructure

import (
	"slices"
	"testing"
)

func TestTreeTraversals(t *testing.T) {
	root := &treeNode{
		Data:  10,
		Left:  &treeNode{Data: 8, Right: &treeNode{Data: 6}},
		Right: &treeNode{Data: 12, Left: &treeNode{Data: 5}, Right: &treeNode{Data: 1}},
	}
	for _, test := range []struct {
		name string
		walk func(*treeNode) []int
		want []int
	}{
		{"pre-order", (*treeNode).PreOrder, []int{10, 8, 6, 12, 5, 1}},
		{"iterative pre-order", (*treeNode).PreOrderIterative, []int{10, 8, 6, 12, 5, 1}},
		{"in-order", (*treeNode).InOrder, []int{8, 6, 10, 5, 12, 1}},
		{"iterative in-order", (*treeNode).InOrderIterative, []int{8, 6, 10, 5, 12, 1}},
		{"post-order", (*treeNode).PostOrder, []int{6, 8, 5, 1, 12, 10}},
		{"iterative post-order", (*treeNode).PostOrderIterative, []int{6, 8, 5, 1, 12, 10}},
		{"level-order", (*treeNode).LevelOrder, []int{10, 8, 12, 6, 5, 1}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := test.walk(root); !slices.Equal(got, test.want) {
				t.Errorf("traversal = %v, want %v", got, test.want)
			}
			if got := test.walk(nil); len(got) != 0 {
				t.Errorf("traversal of nil = %v, want no values", got)
			}
		})
	}
	if root.CountNodes() != 6 || root.CountLeaves() != 3 || root.TreeHeight() != 3 {
		t.Fatal("unexpected node count, leaf count or height")
	}
	if root.CountAtLevel(3) != 3 || root.CountAtLevel(0) != 0 || root.CountAtLevel(4) != 0 {
		t.Fatal("unexpected number of nodes at a level")
	}
}

func TestPostOrderFromTraversals(t *testing.T) {
	pre, in := []int{1, 2, 4, 7, 3, 5, 8, 9, 6}, []int{4, 7, 2, 1, 8, 5, 9, 3, 6}
	want := []int{7, 4, 2, 8, 9, 5, 6, 3, 1}
	if got, ok := PostOrderFromTraversals(pre, in); !ok || !slices.Equal(got, want) {
		t.Fatalf("PostOrderFromTraversals = (%v, %t), want (%v, true)", got, ok, want)
	}
	for _, test := range []struct{ pre, in []int }{
		{[]int{1}, nil},
		{[]int{1, 2}, []int{1, 3}},
		{[]int{1, 1}, []int{1, 1}},
	} {
		if _, ok := PostOrderFromTraversals(test.pre, test.in); ok {
			t.Errorf("inconsistent traversals were accepted: %v, %v", test.pre, test.in)
		}
	}
}

func TestTreeNodeNeighbors(t *testing.T) {
	root := &treeNode{Data: 12}
	for _, value := range []int{10, 15, 8, 9, 11, 14, 16} {
		root.InsertNode(value)
	}
	for key, want := range map[int]int{14: 12, 10: 9, 11: 10} {
		if got := root.Predecessor(key); got == nil || got.Value() != want {
			t.Errorf("predecessor of %d = %v, want %d", key, got, want)
		}
	}
	for key, want := range map[int]int{11: 12, 8: 9, 14: 15} {
		if got := root.Successor(key); got == nil || got.Value() != want {
			t.Errorf("successor of %d = %v, want %d", key, got, want)
		}
	}
	if root.Predecessor(8) != nil || root.Successor(16) != nil {
		t.Error("a boundary node unexpectedly has a neighbor")
	}
}
