package leetcode

import "testing"

func TestIsBalanced(t *testing.T) {
	if got := isBalanced(nil); got != true {
		t.Errorf("isBalanced(nil) = %v, want %v", got, true)
	}
	if got := isBalanced(&TreeNode{Val: 1, Left: &TreeNode{Val: 2}, Right: &TreeNode{Val: 3}}); got != true {
		t.Errorf("isBalanced(&TreeNode{Val: 1, Left: &TreeNode{Val: 2}, Right: &TreeNode{Val: 3}}) = %v, want %v", got, true)
	}
	if got := isBalanced(&TreeNode{Val: 1, Left: &TreeNode{Val: 2, Left: &TreeNode{Val: 3}}}); got != false {
		t.Errorf("isBalanced(&TreeNode{Val: 1, Left: &TreeNode{Val: 2, Left: &TreeNode{Val: 3}}}) = %v, want %v", got, false)
	}
}
