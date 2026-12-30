package leetcode

import "testing"

func TestHasPathSum(t *testing.T) {
	if got := hasPathSum(nil, 0); got != false {
		t.Errorf("hasPathSum(nil, 0) = %v, want %v", got, false)
	}
	if got := hasPathSum(&TreeNode{Val: 1, Left: &TreeNode{Val: -2}}, -1); got != true {
		t.Errorf("hasPathSum(&TreeNode{Val: 1, Left: &TreeNode{Val: -2}}, -1) = %v, want %v", got, true)
	}
	if got := hasPathSum(&TreeNode{Val: 1, Left: &TreeNode{Val: -2}}, 1); got != false {
		t.Errorf("hasPathSum(&TreeNode{Val: 1, Left: &TreeNode{Val: -2}}, 1) = %v, want %v", got, false)
	}
}
