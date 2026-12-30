package leetcode

import "testing"

func TestCountNodes(t *testing.T) {
	if got := countNodes(nil); got != 0 {
		t.Errorf("countNodes(nil) = %v, want %v", got, 0)
	}
	if got := countNodes(&TreeNode{Val: 1, Left: &TreeNode{Val: 2}}); got != 2 {
		t.Errorf("countNodes(&TreeNode{Val: 1, Left: &TreeNode{Val: 2}}) = %v, want %v", got, 2)
	}
	if got := countNodes(&TreeNode{Val: 1, Left: &TreeNode{Val: 2, Left: &TreeNode{Val: 4}}, Right: &TreeNode{Val: 3}}); got != 4 {
		t.Errorf("countNodes(&TreeNode{Val: 1, Left: &TreeNode{Val: 2, Left: &TreeNode{Val: 4}}, Right: &TreeNode{Val: 3}}) = %v, want %v", got, 4)
	}
}
