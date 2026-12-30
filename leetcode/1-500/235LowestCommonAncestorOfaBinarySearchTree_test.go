package leetcode

import "testing"

func TestLowestCommonAncestor(t *testing.T) {
	left := &TreeNode{Val: 2, Right: &TreeNode{Val: 4}}
	right := &TreeNode{Val: 8}
	root := &TreeNode{Val: 6, Left: left, Right: right}
	if got := lowestCommonAncestor(root, left, right); got != root {
		t.Fatalf("LCA across both subtrees = %v, want the root", got)
	}
	if got := lowestCommonAncestor(root, left, left.Right); got != left {
		t.Fatalf("LCA with an ancestor as input = %v, want the ancestor itself", got)
	}
}
