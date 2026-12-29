package datastructure

import "testing"

func TestInsertNodePreservesChildren(t *testing.T) {
	right := &treeNode{Data: 8}
	root := &treeNode{Data: 5, Right: right}
	root.InsertNode(3)
	root.InsertNode(9)

	if root.Search(8) != right || root.Left == nil || root.Left.Value() != 3 ||
		right.Right == nil || right.Right.Value() != 9 {
		t.Fatal("inserting 3 and 9 into a tree containing 5 and 8 broke the BST")
	}
}
