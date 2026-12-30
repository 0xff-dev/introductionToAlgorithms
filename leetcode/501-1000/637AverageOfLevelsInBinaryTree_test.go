package leetcode

import (
	"math"
	"slices"
	"testing"
)

func TestLC637Examples(t *testing.T) {
	tests := []struct {
		root *TreeNode
		want []float64
	}{
		{
			root: &TreeNode{Val: 3, Left: &TreeNode{Val: 9}, Right: &TreeNode{Val: 20, Left: &TreeNode{Val: 15}, Right: &TreeNode{Val: 7}}},
			want: []float64{3.0, 14.5, 11.0},
		},
		{
			root: &TreeNode{Val: 3, Left: &TreeNode{Val: 9, Left: &TreeNode{Val: 15}, Right: &TreeNode{Val: 7}}, Right: &TreeNode{Val: 20}},
			want: []float64{3.0, 14.5, 11.0},
		},
	}
	for i, test := range tests {
		got := averageOfLevels(test.root)
		if !slices.EqualFunc(got, test.want, func(a, b float64) bool { return math.Abs(a-b) <= 1e-6*max(1, math.Abs(b)) }) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
