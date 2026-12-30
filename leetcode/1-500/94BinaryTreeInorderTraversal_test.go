package leetcode

import "testing"

func TestInOrderTraversal(t *testing.T) {
	tree := &TreeNode{Val: 1, Left: nil, Right: &TreeNode{Val: 2, Left: &TreeNode{Val: 3, Left: nil, Right: nil}, Right: nil}}
	r := inorderTraversal(tree)
	t.Log(r)
}
