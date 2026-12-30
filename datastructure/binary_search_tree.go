// 二叉搜索树
package datastructure

func (tNode *treeNode) Search(key int) *treeNode {
	if tNode == nil {
		return nil
	}
	if tNode.Value() == key {
		return tNode
	} else if tNode.Value() < key {
		return tNode.Right.Search(key)
	} else {
		return tNode.Left.Search(key)
	}
}

// 最小公共祖先
func (tNode *treeNode) LCA(node1, node2 *treeNode) *treeNode {
	if tNode == nil {
		return nil
	}
	if tNode == node1 || tNode == node2 {
		return tNode
	}
	left := tNode.Left.LCA(node1, node2)
	right := tNode.Right.LCA(node1, node2)
	if left != nil && right != nil {
		return tNode
	}
	if left == nil {
		return right
	}
	return left
}

func (root *treeNode) findNodeAndAncestor(key int, predecessor bool) (node, parent, ancestor *treeNode) {
	for node = root; node != nil; {
		value := node.Value()
		if key == value {
			return node, parent, ancestor
		}
		parent = node
		if key < value {
			if !predecessor {
				ancestor = node
			}
			node = node.Left
		} else {
			if predecessor {
				ancestor = node
			}
			node = node.Right
		}
	}
	return nil, parent, ancestor
}

func leftmostNode(node *treeNode) (parent, leftmost *treeNode) {
	for node.Left != nil {
		parent, node = node, node.Left
	}
	return parent, node
}

func rightmostNode(node *treeNode) *treeNode {
	for node.Right != nil {
		node = node.Right
	}
	return node
}

func (root *treeNode) Predecessor(key int) *treeNode {
	node, _, ancestor := root.findNodeAndAncestor(key, true)
	if node == nil {
		return nil
	}
	if node.Left != nil {
		return rightmostNode(node.Left)
	}
	return ancestor
}

func (root *treeNode) Successor(key int) *treeNode {
	node, _, ancestor := root.findNodeAndAncestor(key, false)
	if node == nil {
		return nil
	}
	if node.Right != nil {
		_, successor := leftmostNode(node.Right)
		return successor
	}
	return ancestor
}

// 改写原树，Left 是前驱，Right 是后继。
func (root *treeNode) ToDoublyLinkedList() *treeNode {
	var head, tail *treeNode
	var walk func(*treeNode)
	walk = func(node *treeNode) {
		if node == nil {
			return
		}
		walk(node.Left)
		node.Left = tail
		node.Parent = nil
		if tail == nil {
			head = node
		} else {
			tail.Right = node
		}
		tail = node
		walk(node.Right)
	}
	walk(root)
	return head
}

// 先不管平衡的问题
func (tNode *treeNode) InsertNode(val int) {
	insert(tNode, val)
}

func insert(root *treeNode, val int) {
	walker := root
	var father *treeNode
	var cmp int
	for walker != nil {
		father = walker
		cmp, _ = walker.Data.(int)
		if cmp > val {
			walker = walker.Left
		} else {
			walker = walker.Right
		}
	}
	if father == nil {
		return
	}
	node := &treeNode{Data: val, Parent: father}
	if cmp > val {
		father.Left = node
	} else {
		father.Right = node
	}
}

// 搜索二叉树节点分几种情况
// 1. 没有任何节点的时候直接删除就好
// 2. 只有一个孩子，那么，这个孩子替代他即可
// 3. 有连个孩子，那么需要找目标节点的后继，
// 目前首先有点啰嗦，周末精简
func DeleteNode(root **treeNode, val int) {
	if root == nil {
		return
	}
	node, parent, _ := (*root).findNodeAndAncestor(val, false)
	if node == nil {
		return
	}

	replacement := node.Right
	if node.Right == nil {
		replacement = node.Left
	} else if node.Left != nil {
		successorParent, successor := leftmostNode(node.Right)
		if successorParent != nil {
			successorParent.Left = successor.Right
			if successor.Right != nil {
				successor.Right.Parent = successorParent
			}
			successor.Right = node.Right
			successor.Right.Parent = successor
		}
		successor.Left = node.Left
		successor.Left.Parent = successor
		replacement = successor
	}

	if parent == nil {
		*root = replacement
	} else if parent.Left == node {
		parent.Left = replacement
	} else {
		parent.Right = replacement
	}
	if replacement != nil {
		replacement.Parent = parent
	}
}
