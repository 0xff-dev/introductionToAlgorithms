package leetcode

import "testing"

func TestRob337(t *testing.T) {
	if got := rob337(&TreeNode{Val: 0}); got != 0 {
		t.Errorf("rob337(&TreeNode{Val: 0}) = %v, want %v", got, 0)
	}
	if got := rob337(&TreeNode{Val: 3, Left: &TreeNode{Val: 2, Right: &TreeNode{Val: 3}}, Right: &TreeNode{Val: 3, Right: &TreeNode{Val: 1}}}); got != 7 {
		t.Errorf("rob337(&TreeNode{Val: 3, Left: &TreeNode{Val: 2, Right: &TreeNode{Val: 3}}, Right: &TreeNode{Val: 3, Right: &TreeNode{Val: 1}}}) = %v, want %v", got, 7)
	}
}
