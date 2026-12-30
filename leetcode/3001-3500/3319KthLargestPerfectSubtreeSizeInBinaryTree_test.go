package leetcode

import (
	"testing"
)

func TestLC3319Examples(t *testing.T) {
	tests := []struct {
		root *TreeNode
		k    int
		want int
	}{
		{
			root: &TreeNode{Val: 1, Left: &TreeNode{Val: 2, Left: &TreeNode{Val: 4}, Right: &TreeNode{Val: 5}}, Right: &TreeNode{Val: 3, Left: &TreeNode{Val: 6}, Right: &TreeNode{Val: 7}}},
			k:    1,
			want: 7,
		},
		{
			root: &TreeNode{Val: 1, Left: &TreeNode{Val: 2, Right: &TreeNode{Val: 4}}, Right: &TreeNode{Val: 3}},
			k:    3,
			want: -1,
		},
	}
	for i, test := range tests {
		got := kthLargestPerfectSubtree(test.root, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
