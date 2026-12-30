package leetcode

import (
	"testing"
)

func TestLC965Examples(t *testing.T) {
	tests := []struct {
		root *TreeNode
		want bool
	}{
		{
			root: &TreeNode{Val: 1, Left: &TreeNode{Val: 1, Left: &TreeNode{Val: 1}, Right: &TreeNode{Val: 1}}, Right: &TreeNode{Val: 1, Right: &TreeNode{Val: 1}}},
			want: true,
		},
		{
			root: &TreeNode{Val: 2, Left: &TreeNode{Val: 2, Left: &TreeNode{Val: 5}, Right: &TreeNode{Val: 2}}, Right: &TreeNode{Val: 2}},
			want: false,
		},
	}
	for i, test := range tests {
		got := isUnivalTree(test.root)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
