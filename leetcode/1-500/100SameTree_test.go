package leetcode

import "testing"

func TestIsSameTree(t *testing.T) {
	tree1 := &TreeNode{
		Val:   1,
		Left:  &TreeNode{Val: 2, Left: nil, Right: nil},
		Right: &TreeNode{Val: 3, Left: nil, Right: nil},
	}

	if !isSameTree(tree1, tree1) {
		t.Fatalf("expect true return false")
	}

	if isSameTree(tree1, nil) {
		t.Fatalf("expece false return true")
	}

	tree2 := &TreeNode{Val: 1, Left: nil, Right: nil}
	if isSameTree(tree1, tree2) {
		t.Fatalf("expect false return true")
	}

	tree1 = &TreeNode{
		Val:   1,
		Left:  &TreeNode{Val: 2, Left: nil, Right: nil},
		Right: &TreeNode{Val: 1, Left: nil, Right: nil},
	}
	tree2 = &TreeNode{
		Val:   1,
		Left:  &TreeNode{Val: 1, Left: nil, Right: nil},
		Right: &TreeNode{Val: 2, Left: nil, Right: nil},
	}

	if isSameTree(tree1, tree2) {
		t.Fatalf("expect false return true")
	}
}
