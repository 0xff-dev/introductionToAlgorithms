package leetcode

import (
	"reflect"
	"testing"
)

func TestLC617Examples(t *testing.T) {
	tests := []struct {
		root1 *TreeNode
		root2 *TreeNode
		want  *TreeNode
	}{
		{
			root1: &TreeNode{Val: 1, Left: &TreeNode{Val: 3, Left: &TreeNode{Val: 5}}, Right: &TreeNode{Val: 2}},
			root2: &TreeNode{Val: 2, Left: &TreeNode{Val: 1, Right: &TreeNode{Val: 4}}, Right: &TreeNode{Val: 3, Right: &TreeNode{Val: 7}}},
			want:  &TreeNode{Val: 3, Left: &TreeNode{Val: 4, Left: &TreeNode{Val: 5}, Right: &TreeNode{Val: 4}}, Right: &TreeNode{Val: 5, Right: &TreeNode{Val: 7}}},
		},
		{
			root1: &TreeNode{Val: 1},
			root2: &TreeNode{Val: 1, Left: &TreeNode{Val: 2}},
			want:  &TreeNode{Val: 2, Left: &TreeNode{Val: 2}},
		},
	}
	for i, test := range tests {
		got := mergeTrees(test.root1, test.root2)
		if !reflect.DeepEqual(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
