package leetcode

import (
	"reflect"
	"testing"
)

func TestLC889Examples(t *testing.T) {
	tests := []struct {
		preorder  []int
		postorder []int
		want      *TreeNode
	}{
		{
			preorder:  []int{1, 2, 4, 5, 3, 6, 7},
			postorder: []int{4, 5, 2, 6, 7, 3, 1},
			want:      &TreeNode{Val: 1, Left: &TreeNode{Val: 2, Left: &TreeNode{Val: 4}, Right: &TreeNode{Val: 5}}, Right: &TreeNode{Val: 3, Left: &TreeNode{Val: 6}, Right: &TreeNode{Val: 7}}},
		},
		{
			preorder:  []int{1},
			postorder: []int{1},
			want:      &TreeNode{Val: 1},
		},
	}
	for i, test := range tests {
		got := constructFromPrePost(test.preorder, test.postorder)
		if !reflect.DeepEqual(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
