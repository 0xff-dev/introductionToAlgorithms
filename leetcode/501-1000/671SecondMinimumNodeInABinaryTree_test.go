package leetcode

import (
	"testing"
)

func TestLC671Examples(t *testing.T) {
	tests := []struct {
		root *TreeNode
		want int
	}{
		{
			root: &TreeNode{Val: 2, Left: &TreeNode{Val: 2}, Right: &TreeNode{Val: 5, Left: &TreeNode{Val: 5}, Right: &TreeNode{Val: 7}}},
			want: 5,
		},
		{
			root: &TreeNode{Val: 2, Left: &TreeNode{Val: 2}, Right: &TreeNode{Val: 2}},
			want: -1,
		},
	}
	for i, test := range tests {
		got := findSecondMinimumValue(test.root)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
