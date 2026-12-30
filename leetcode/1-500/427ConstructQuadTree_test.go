package leetcode

import "testing"

func TestConstructQuadTree(t *testing.T) {
	leaf := construct([][]int{{1, 1}, {1, 1}})
	if leaf == nil || !leaf.IsLeaf || !leaf.Val ||
		leaf.TopLeft != nil || leaf.TopRight != nil || leaf.BottomLeft != nil || leaf.BottomRight != nil {
		t.Fatal("a uniform grid should produce one leaf")
	}

	root := construct([][]int{{0, 1}, {1, 0}})
	if root == nil || root.IsLeaf {
		t.Fatal("a non-uniform grid should be split")
	}
	children := []*QuadNode{root.TopLeft, root.TopRight, root.BottomLeft, root.BottomRight}
	for i, want := range []bool{false, true, true, false} {
		if child := children[i]; child == nil || !child.IsLeaf || child.Val != want {
			t.Errorf("child %d = %v, want a leaf with value %t", i, child, want)
		}
	}
}
