package leetcode

import (
	"reflect"
	"testing"
)

func TestInvertTree(t *testing.T) {
	tree := &TreeNode{
		Val:   1,
		Left:  &TreeNode{Val: 2, Right: &TreeNode{Val: 4}},
		Right: &TreeNode{Val: 3},
	}
	want := &TreeNode{
		Val:   1,
		Left:  &TreeNode{Val: 3},
		Right: &TreeNode{Val: 2, Left: &TreeNode{Val: 4}},
	}
	if got := invertTree(tree); !reflect.DeepEqual(got, want) {
		t.Fatalf("inverted tree levels = %v, want %v with left and right swapped", got.LevelValues(), want.LevelValues())
	}
	if invertTree(nil) != nil {
		t.Fatal("inverting a nil tree should produce nil")
	}
}
