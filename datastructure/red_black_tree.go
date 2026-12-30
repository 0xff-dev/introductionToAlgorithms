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

func (rb *RBTree) insertFixup(node *treeNode) {
	for node.Parent != nil && node.Parent.Color == red {
		grandFather := node.Parent.Parent
		if node.Parent == grandFather.Left {
			uncle := grandFather.Right
			if uncle != nil && uncle.Color == red {
				grandFather.Color = red
				uncle.Color = black
				node.Parent.Color = black
				node = grandFather
			} else {
				if node == node.Parent.Right {
					node = node.Parent
					rb.rbLeftRotate(node)
					grandFather = node.Parent.Parent
				}
				node.Parent.Color = black
				grandFather.Color = red
				rb.rbRightRotate(grandFather)
			}
		} else {
			// mirror, right children
			uncle := grandFather.Left
			if uncle != nil && uncle.Color == red {
				grandFather.Color = red
				uncle.Color = black
				node.Parent.Color = black
				node = grandFather
			} else {
				if node == node.Parent.Left {
					node = node.Parent
					rb.rbRightRotate(node)
					grandFather = node.Parent.Parent
				}
				node.Parent.Color = black
				grandFather.Color = red
				rb.rbLeftRotate(grandFather)
			}
		}
	}
	rb.Root.Color = black
}

func (rb *RBTree) Insert(val int) {
	node := &treeNode{
		Data:  val,
		Color: red,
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
	rb.insertFixup(node)
}

func isRed(node *treeNode) bool {
	return node != nil && node.Color == red
}

func (rb *RBTree) deleteFixup(node, parent *treeNode) {
	for node != rb.Root && !isRed(node) {
		if node == parent.Left {
			sibling := parent.Right
			if isRed(sibling) {
				sibling.Color = black
				parent.Color = red
				rb.rbLeftRotate(parent)
				sibling = parent.Right
			}
			if sibling == nil || !isRed(sibling.Left) && !isRed(sibling.Right) {
				if sibling != nil {
					sibling.Color = red
				}
				node, parent = parent, parent.Parent
				continue
			}
			if !isRed(sibling.Right) {
				sibling.Left.Color = black
				sibling.Color = red
				rb.rbRightRotate(sibling)
				sibling = parent.Right
			}
			sibling.Color = parent.Color
			parent.Color = black
			sibling.Right.Color = black
			rb.rbLeftRotate(parent)
		} else {
			sibling := parent.Left
			if isRed(sibling) {
				sibling.Color = black
				parent.Color = red
				rb.rbRightRotate(parent)
				sibling = parent.Left
			}
			if sibling == nil || !isRed(sibling.Left) && !isRed(sibling.Right) {
				if sibling != nil {
					sibling.Color = red
				}
				node, parent = parent, parent.Parent
				continue
			}
			if !isRed(sibling.Left) {
				sibling.Right.Color = black
				sibling.Color = red
				rb.rbLeftRotate(sibling)
				sibling = parent.Left
			}
			sibling.Color = parent.Color
			parent.Color = black
			sibling.Left.Color = black
			rb.rbRightRotate(parent)
		}
		node = rb.Root
	}
	if node != nil {
		node.Color = black
	}
}

// node 必须属于这棵树。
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
		rb.transplant(node, replacement)
	case node.Right == nil:
		replacement = node.Left
		rb.transplant(node, replacement)
	default:
		_, successor := leftmostNode(node.Right)
		removedColor = successor.Color
		replacement = successor.Right
		parent = successor
		if successor.Parent != node {
			parent = successor.Parent
			rb.transplant(successor, replacement)
			successor.Right = node.Right
			successor.Right.Parent = successor
		}
		rb.transplant(node, successor)
		successor.Left = node.Left
		successor.Left.Parent = successor
		successor.Color = node.Color
	}

	if removedColor == black {
		rb.deleteFixup(replacement, parent)
	}
	node.Left, node.Right, node.Parent = nil, nil, nil
}

func (rb *RBTree) transplant(pre, now *treeNode) {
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
