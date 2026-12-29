package datastructure

import "log"

func NewRBTree() *RBTree {
	return &RBTree{
		Root: nil,
	}
}

func (rb *RBTree) rbLeftRotate(node *treeNode) {
	right := node.Right
	node.Right = right.Left
	if right.Left != nil {
		right.Left.Parent = node
	}
	right.Parent = node.Parent
	if node.Parent == nil {
		rb.Root = right
	} else {
		if node == node.Parent.Left {
			node.Parent.Left = right
		} else {
			node.Parent.Right = right
		}
	}
	right.Left = node
	node.Parent = right
}

func (rb *RBTree) rbRightRotate(node *treeNode) {
	left := node.Left
	node.Left = left.Right
	if left.Right != nil {
		left.Right.Parent = node
	}
	left.Parent = node.Parent
	if node.Parent == nil {
		rb.Root = left
	} else {
		if node == node.Parent.Left {
			node.Parent.Left = left
		} else {
			node.Parent.Right = left
		}
	}
	left.Right = node
	node.Parent = left
}

func (rb *RBTree) InsertFixup(node *treeNode) {
	for node.Parent != nil && node.Parent.Color == RED {
		grandFather := node.Parent.Parent
		if node.Parent == grandFather.Left {
			uncle := grandFather.Right
			if uncle != nil && uncle.Color == RED {
				grandFather.Color = RED
				uncle.Color = BLACk
				node.Parent.Color = BLACk
				node = grandFather
			} else {
				if node == node.Parent.Right {
					node = node.Parent
					rb.rbLeftRotate(node)
					grandFather = node.Parent.Parent
				}
				node.Parent.Color = BLACk
				grandFather.Color = RED
				rb.rbRightRotate(grandFather)
			}
		} else {
			// mirror, right children
			uncle := grandFather.Left
			if uncle != nil && uncle.Color == RED {
				grandFather.Color = RED
				uncle.Color = BLACk
				node.Parent.Color = BLACk
				node = grandFather
			} else {
				if node == node.Parent.Left {
					node = node.Parent
					rb.rbRightRotate(node)
					grandFather = node.Parent.Parent
				}
				node.Parent.Color = BLACk
				grandFather.Color = RED
				rb.rbLeftRotate(grandFather)
			}
		}
	}
	rb.Root.Color = BLACk
}

func (rb *RBTree) Insert(val int) {
	node := &treeNode{
		Data:  val,
		Color: RED,
	}
	cur := rb.Root
	var father *treeNode
	for cur != nil {
		father = cur
		if val < cur.Value() {
			cur = cur.Left
		} else if val > cur.Value() {
			cur = cur.Right
		} else {
			log.Print("duplicate val")
			return
		}
	}
	if father == nil {
		rb.Root = node
	} else {
		if val < father.Value() {
			father.Left = node
		} else {
			father.Right = node
		}
	}
	node.Parent = father
	rb.InsertFixup(node)
}

func isRed(node *treeNode) bool {
	return node != nil && node.Color == RED
}

func (rb *RBTree) DeleteFixup(node *treeNode) {
	if node != nil {
		rb.deleteFixup(node, node.Parent)
	}
}

func (rb *RBTree) deleteFixup(node, parent *treeNode) {
	for node != rb.Root && !isRed(node) {
		if node == parent.Left {
			sibling := parent.Right
			if isRed(sibling) {
				sibling.Color = BLACk
				parent.Color = RED
				rb.rbLeftRotate(parent)
				sibling = parent.Right
			}
			if sibling == nil || !isRed(sibling.Left) && !isRed(sibling.Right) {
				if sibling != nil {
					sibling.Color = RED
				}
				node, parent = parent, parent.Parent
				continue
			}
			if !isRed(sibling.Right) {
				sibling.Left.Color = BLACk
				sibling.Color = RED
				rb.rbRightRotate(sibling)
				sibling = parent.Right
			}
			sibling.Color = parent.Color
			parent.Color = BLACk
			sibling.Right.Color = BLACk
			rb.rbLeftRotate(parent)
		} else {
			sibling := parent.Left
			if isRed(sibling) {
				sibling.Color = BLACk
				parent.Color = RED
				rb.rbRightRotate(parent)
				sibling = parent.Left
			}
			if sibling == nil || !isRed(sibling.Left) && !isRed(sibling.Right) {
				if sibling != nil {
					sibling.Color = RED
				}
				node, parent = parent, parent.Parent
				continue
			}
			if !isRed(sibling.Left) {
				sibling.Right.Color = BLACk
				sibling.Color = RED
				rb.rbLeftRotate(sibling)
				sibling = parent.Left
			}
			sibling.Color = parent.Color
			parent.Color = BLACk
			sibling.Left.Color = BLACk
			rb.rbRightRotate(parent)
		}
		node = rb.Root
	}
	if node != nil {
		node.Color = BLACk
	}
}

// Delete removes a node from this tree. The node must belong to the tree.
func (rb *RBTree) Delete(node *treeNode) {
	if node == nil {
		return
	}

	removedColor := node.Color
	parent := node.Parent
	var replacement *treeNode
	switch {
	case node.Left == nil:
		replacement = node.Right
		rb.RB_TRANSPLANT(node, replacement)
	case node.Right == nil:
		replacement = node.Left
		rb.RB_TRANSPLANT(node, replacement)
	default:
		_, successor := GetNode(node.Right, false)
		removedColor = successor.Color
		replacement = successor.Right
		parent = successor
		if successor.Parent != node {
			parent = successor.Parent
			rb.RB_TRANSPLANT(successor, replacement)
			successor.Right = node.Right
			successor.Right.Parent = successor
		}
		rb.RB_TRANSPLANT(node, successor)
		successor.Left = node.Left
		successor.Left.Parent = successor
		successor.Color = node.Color
	}

	if removedColor == BLACk {
		rb.deleteFixup(replacement, parent)
	}
	node.Left, node.Right, node.Parent = nil, nil, nil
}

func (rb *RBTree) RB_TRANSPLANT(pre, now *treeNode) {
	if pre.Parent == nil {
		rb.Root = now
	} else if pre == pre.Parent.Left {
		pre.Parent.Left = now
	} else {
		pre.Parent.Right = now
	}
	if now != nil {
		now.Parent = pre.Parent
	}
}
