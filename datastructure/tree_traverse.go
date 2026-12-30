package datastructure

import "slices"

func (root *treeNode) PreOrder() []int {
	var values []int
	var walk func(*treeNode)
	walk = func(node *treeNode) {
		if node == nil {
			return
		}
		values = append(values, node.Value())
		walk(node.Left)
		walk(node.Right)
	}
	walk(root)
	return values
}

func (root *treeNode) InOrder() []int {
	var values []int
	var walk func(*treeNode)
	walk = func(node *treeNode) {
		if node == nil {
			return
		}
		walk(node.Left)
		values = append(values, node.Value())
		walk(node.Right)
	}
	walk(root)
	return values
}

func (root *treeNode) PostOrder() []int {
	var values []int
	var walk func(*treeNode)
	walk = func(node *treeNode) {
		if node == nil {
			return
		}
		walk(node.Left)
		walk(node.Right)
		values = append(values, node.Value())
	}
	walk(root)
	return values
}

func (root *treeNode) PreOrderIterative() []int {
	var values []int
	stack := NewStack()
	for node := root; node != nil || !stack.Empty(); {
		for ; node != nil; node = node.Left {
			values = append(values, node.Value())
			stack.Push(node)
		}
		node, _ = stack.Pop()
		node = node.Right
	}
	return values
}

func (root *treeNode) InOrderIterative() []int {
	var values []int
	stack := NewStack()
	for node := root; node != nil || !stack.Empty(); {
		for ; node != nil; node = node.Left {
			stack.Push(node)
		}
		node, _ = stack.Pop()
		values = append(values, node.Value())
		node = node.Right
	}
	return values
}

func (root *treeNode) PostOrderIterative() []int {
	var values []int
	stack := NewStack()
	for node := root; node != nil || !stack.Empty(); {
		for ; node != nil; node = node.Right {
			values = append(values, node.Value())
			stack.Push(node)
		}
		node, _ = stack.Pop()
		node = node.Left
	}
	slices.Reverse(values)
	return values
}

func (root *treeNode) LevelOrder() []int {
	if root == nil {
		return nil
	}

	var values []int
	queue := NewQueue()
	queue.Enqueue(root)
	for !queue.Empty() {
		node := queue.Dequeue()
		values = append(values, node.Value())
		if node.Left != nil {
			queue.Enqueue(node.Left)
		}
		if node.Right != nil {
			queue.Enqueue(node.Right)
		}
	}
	return values
}

func (root *treeNode) CountNodes() int {
	if root == nil {
		return 0
	}
	return 1 + root.Left.CountNodes() + root.Right.CountNodes()
}

func (root *treeNode) CountLeaves() int {
	if root == nil {
		return 0
	}
	if root.Left == nil && root.Right == nil {
		return 1
	}
	return root.Left.CountLeaves() + root.Right.CountLeaves()
}

// 高度按节点数算。
func (root *treeNode) TreeHeight() int {
	if root == nil {
		return 0
	}
	return 1 + max(root.Left.TreeHeight(), root.Right.TreeHeight())
}

func (root *treeNode) CountAtLevel(level int) int {
	if root == nil || level < 1 {
		return 0
	}
	if level == 1 {
		return 1
	}
	return root.Left.CountAtLevel(level-1) + root.Right.CountAtLevel(level-1)
}

// 节点值不能重复。
func PostOrderFromTraversals(preOrder, inOrder []int) ([]int, bool) {
	if len(preOrder) != len(inOrder) {
		return nil, false
	}

	positions := make(map[int]int, len(inOrder))
	for i, value := range inOrder {
		if _, exists := positions[value]; exists {
			return nil, false
		}
		positions[value] = i
	}

	var postOrder []int
	next := 0
	var walk func(int, int) bool
	walk = func(left, right int) bool {
		if left == right {
			return true
		}
		value := preOrder[next]
		split, exists := positions[value]
		if !exists || split < left || split >= right {
			return false
		}
		next++
		if !walk(left, split) || !walk(split+1, right) {
			return false
		}
		postOrder = append(postOrder, value)
		return true
	}
	if !walk(0, len(inOrder)) {
		return nil, false
	}
	return postOrder, true
}
