package leetcode

import "testing"

func TestIsValidBST(t *testing.T) {
	tree := &TreeNode{Val: 2, Left: &TreeNode{Val: 1, Left: nil, Right: nil}, Right: &TreeNode{Val: 3, Left: nil, Right: nil}}
	if !isValidBST(tree) {
		t.Fatalf("is bst tree")
	}

	tree = &TreeNode{Val: 5, Left: &TreeNode{Val: 1, Left: nil, Right: nil}, Right: &TreeNode{Val: 4, Left: &TreeNode{Val: 3, Left: nil, Right: nil}, Right: &TreeNode{Val: 6, Left: nil, Right: nil}}}
	if isValidBST(tree) {
		t.Fatalf("isn't bst tree")
	}

	tree = &TreeNode{Val: 5, Left: &TreeNode{Val: 1, Left: nil, Right: nil}, Right: &TreeNode{Val: 6, Left: &TreeNode{Val: 3, Left: nil, Right: nil}, Right: &TreeNode{Val: 6, Left: nil, Right: nil}}}
	if isValidBST(tree) {
		t.Fatalf("isn't bst tree")
	}

	tree = &TreeNode{Val: 1, Left: &TreeNode{Val: 1, Left: nil, Right: nil}, Right: nil}
	if isValidBST(tree) {
		t.Fatalf("isn't bst tree")
	}
}
