package judge

import (
	"reflect"
	"slices"
	"testing"
)

func TestListNodeValues(t *testing.T) {
	var head *ListNode
	if got := head.Values(); got != nil {
		t.Fatalf("nil list values = %v, want nil", got)
	}

	head = &ListNode{Val: 3, Next: &ListNode{Val: -1, Next: &ListNode{Val: 3}}}
	want := []int{3, -1, 3}
	if got := head.Values(); !slices.Equal(got, want) {
		t.Fatalf("list values = %v, want %v", got, want)
	}
}

func TestTreeNodeLevelValues(t *testing.T) {
	var root *TreeNode
	if got := root.LevelValues(); got != nil {
		t.Fatalf("nil tree levels = %v, want nil", got)
	}

	root = &TreeNode{
		Val:   1,
		Left:  &TreeNode{Val: 2, Right: &TreeNode{Val: 4}},
		Right: &TreeNode{Val: 3, Left: &TreeNode{Val: 5}},
	}
	want := [][]int{{1}, {2, 3}, {4, 5}}
	if got := root.LevelValues(); !reflect.DeepEqual(got, want) {
		t.Fatalf("tree levels = %v, want %v", got, want)
	}
}
