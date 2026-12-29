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

func TestDeleteNodeKeepsParentLinks(t *testing.T) {
	root := &treeNode{Data: 10}
	for _, value := range []int{4, 2, 7, 20, 13, 15, 21} {
		root.InsertNode(value)
	}

	DeleteNode(&root, 10)
	if root.Value() != 13 || root.Parent != nil {
		t.Fatal("the successor should replace the root and have no parent")
	}
	for child, parent := range map[int]int{4: 13, 20: 13, 15: 20, 21: 20} {
		node := root.Search(child)
		if node == nil || node.Parent == nil || node.Parent.Value() != parent {
			t.Fatalf("parent of %d should be %d", child, parent)
		}
	}
	if root.Search(10) != nil {
		t.Fatal("deleted value is still present")
	}

	DeleteNode(&root, 2)
	DeleteNode(&root, 4)
	if root.Left == nil || root.Left.Value() != 7 || root.Left.Parent != root {
		t.Fatal("replacement child should keep a working parent link")
	}

	root = &treeNode{Data: 2}
	root.InsertNode(1)
	DeleteNode(&root, 2)
	if root.Value() != 1 || root.Parent != nil {
		t.Fatal("promoting the only child should clear its old parent")
	}
	DeleteNode(nil, 0)
}
