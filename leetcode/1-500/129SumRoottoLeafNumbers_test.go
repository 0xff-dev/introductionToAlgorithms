package leetcode

import "testing"

func TestSumNumbers(t *testing.T) {
	tree := &TreeNode{
		Val:   1,
		Left:  &TreeNode{Val: 2, Left: nil, Right: nil},
		Right: &TreeNode{Val: 3, Left: nil, Right: nil},
	}
	r := sumNumbers(tree)
	if r != 25 {
		t.Fatalf("expect 25 get %d", r)
	}

	tree = &TreeNode{
		Val:   4,
		Left:  &TreeNode{Val: 9, Left: &TreeNode{Val: 5, Left: nil, Right: nil}, Right: &TreeNode{Val: 1, Left: nil, Right: nil}},
		Right: &TreeNode{Val: 0, Left: nil, Right: nil},
	}
	if r = sumNumbers(tree); r != 1026 {
		t.Fatalf("expect 1026 get %d", r)
	}

	tree = &TreeNode{
		Val:   4,
		Left:  &TreeNode{Val: 9, Left: nil, Right: &TreeNode{Val: 1, Left: nil, Right: nil}},
		Right: &TreeNode{Val: 0, Left: nil, Right: nil},
	}
	if r = sumNumbers(tree); r != 531 {
		t.Fatalf("expect 531 get %d", r)
	}
}
