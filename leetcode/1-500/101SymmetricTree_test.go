package leetcode

import "testing"

func TestIsSymmetric(t *testing.T) {
	if got := isSymmetric(&TreeNode{Val: 1}); got != true {
		t.Errorf("isSymmetric(&TreeNode{Val: 1}) = %v, want %v", got, true)
	}
	if got := isSymmetric(&TreeNode{Val: 1, Left: &TreeNode{Val: 2}, Right: &TreeNode{Val: 2}}); got != true {
		t.Errorf("isSymmetric(&TreeNode{Val: 1, Left: &TreeNode{Val: 2}, Right: &TreeNode{Val: 2}}) = %v, want %v", got, true)
	}
	if got := isSymmetric(&TreeNode{Val: 1, Right: &TreeNode{Val: 2}}); got != false {
		t.Errorf("isSymmetric(&TreeNode{Val: 1, Right: &TreeNode{Val: 2}}) = %v, want %v", got, false)
	}
}
