// btree
package datastructure

import "fmt"

/*
b树特性
1. 每个节点有如下的特性
	n 是存储在节点的关键字的个数
	[n]interface 存储n个关键字
    leaf 是否是叶子节点
2. 	[n]childes 指向孩子指针
3. 节点关键字对孩子节点范围的分割
k1 <= key1 <= k2 <= key2 ...
4. 每个叶节点具有相同的深度
5. 每个节点包含的关键字有上下限，用一个被称为B树的最小度数t固定数字来表示边界, t>=2
6. 出根节点外，每个节点至少包含t-1个关键字， 最多是2t-1, 当一个节点刚好是2t-1个关键字的时候，称节点是满的。

*/

const t = 5

type bTreeNode struct {
	N       int          // key count
	Keys    []int        // key words
	Leaf    bool         // is leaf node ? true, false
	Childes []*bTreeNode // childes pointer array map[string]*bTreeNode限制了类型
}

type bTree struct {
	Root *bTreeNode
}

func (bt *bTreeNode) String() {
	fmt.Println("key:-------------")
	for i := 1; i <= bt.N; i++ {
		fmt.Print(bt.Keys[i], " ")
	}
	fmt.Println("child-------")
	for _, c := range bt.Childes {
		if c == nil {
			continue
		}
		c.String()
	}
}

func newbTreeNode() *bTreeNode {
	return &bTreeNode{
		N:       0,
		Keys:    make([]int, 2*t), // max = 2*t-1, index from 1
		Leaf:    true,
		Childes: make([]*bTreeNode, 2*t), // max = 2*t, because range
	}
}

func (bt *bTree) Insert(k int) {
	if bt.Root == nil {
		bt.Root = newbTreeNode()
	}
	root := bt.Root
	if root.N == 2*t-1 {
		// full
		s := newbTreeNode()
		bt.Root = s
		s.N = 0
		s.Leaf = false
		s.Childes[0] = root
		bTreeSplitChild(s, 0)
		bTreeInsertNonFull(s, k)
		return
	}
	bTreeInsertNonFull(root, k)
}

func bTreeSearch(root *bTreeNode, k int) *bTreeNode {
	if root == nil {
		return nil
	}

	index := 1
	for ; index <= root.N && k > root.Keys[index]; index++ {
	}

	if index <= root.N && k == root.Keys[index] {
		return root
	} else if root.isLeaf() {
		// leaf node
		return nil
	}

	return bTreeSearch(root.Childes[index-1], k)
}

// bTreeSplitChild splits a full child of a non-full parent.
func bTreeSplitChild(root *bTreeNode, index int) {
	left := root.Childes[index]
	right := newbTreeNode()
	right.Leaf = left.Leaf
	right.N = t - 1
	median := left.Keys[t]

	copy(right.Keys[1:t], left.Keys[t+1:2*t])
	clear(left.Keys[t : 2*t])
	if !left.Leaf {
		copy(right.Childes[:t], left.Childes[t:2*t])
		clear(left.Childes[t : 2*t])
	}
	left.N = t - 1

	copy(root.Keys[index+2:root.N+2], root.Keys[index+1:root.N+1])
	copy(root.Childes[index+2:root.N+2], root.Childes[index+1:root.N+1])
	root.Keys[index+1] = median
	root.Childes[index+1] = right
	root.N++
}

func bTreeInsertNonFull(root *bTreeNode, k int) {
	i := root.N
	if root.isLeaf() {
		// child node
		for i >= 1 && k < root.Keys[i] {
			root.Keys[i+1] = root.Keys[i]
			i--
		}
		root.Keys[i+1] = k
		root.N++
		// todo write disk
		return
	}
	for i >= 1 && k < root.Keys[i] {
		i--
	}

	if root.Childes[i].N == 2*t-1 {
		// full, split
		bTreeSplitChild(root, i)
		// Compare with the figures that have been raised
		if k >= root.Keys[i+1] {
			i++
		}
	}
	bTreeInsertNonFull(root.Childes[i], k)
}

func (bt *bTreeNode) isLeaf() bool {
	return bt.Leaf
}

// Delete removes one occurrence of k, if present.
func (bt *bTree) Delete(k int) {
	if bt.Root == nil {
		return
	}
	bTreeDeleteItem(bt.Root, k)
	if bt.Root.N == 0 && !bt.Root.Leaf {
		bt.Root = bt.Root.Childes[0]
	}
}

func bTreeDeleteItem(node *bTreeNode, key int) {
	index := 1
	for index <= node.N && key > node.Keys[index] {
		index++
	}
	if index <= node.N && key == node.Keys[index] {
		if node.Leaf {
			copy(node.Keys[index:node.N], node.Keys[index+1:node.N+1])
			node.Keys[node.N] = 0
			node.N--
			return
		}
		left, right := node.Childes[index-1], node.Childes[index]
		switch {
		case left.N >= t:
			predecessor := left
			for !predecessor.Leaf {
				predecessor = predecessor.Childes[predecessor.N]
			}
			node.Keys[index] = predecessor.Keys[predecessor.N]
			bTreeDeleteItem(left, node.Keys[index])
		case right.N >= t:
			successor := right
			for !successor.Leaf {
				successor = successor.Childes[0]
			}
			node.Keys[index] = successor.Keys[1]
			bTreeDeleteItem(right, node.Keys[index])
		default:
			bTreeDeleteItem(node.mergeChildren(index), key)
		}
		return
	}
	if node.Leaf {
		return
	}

	childIndex := index - 1
	child := node.Childes[childIndex]
	if child.N == t-1 {
		switch {
		case childIndex > 0 && node.Childes[childIndex-1].N >= t:
			node.borrowFromLeft(childIndex)
		case childIndex < node.N && node.Childes[childIndex+1].N >= t:
			node.borrowFromRight(childIndex)
		case childIndex < node.N:
			child = node.mergeChildren(childIndex + 1)
		default:
			child = node.mergeChildren(childIndex)
		}
	}
	bTreeDeleteItem(child, key)
}

// The separator is a key index, so its children are separator-1 and separator.
func (node *bTreeNode) mergeChildren(separator int) *bTreeNode {
	left, right := node.Childes[separator-1], node.Childes[separator]
	left.Keys[left.N+1] = node.Keys[separator]
	copy(left.Keys[left.N+2:], right.Keys[1:right.N+1])
	copy(left.Childes[left.N+1:], right.Childes[:right.N+1])
	left.N += right.N + 1

	copy(node.Keys[separator:node.N], node.Keys[separator+1:node.N+1])
	copy(node.Childes[separator:node.N], node.Childes[separator+1:node.N+1])
	node.Keys[node.N], node.Childes[node.N] = 0, nil
	node.N--
	return left
}

func (node *bTreeNode) borrowFromLeft(index int) {
	left, child := node.Childes[index-1], node.Childes[index]
	copy(child.Keys[2:child.N+2], child.Keys[1:child.N+1])
	copy(child.Childes[1:child.N+2], child.Childes[:child.N+1])
	child.Keys[1] = node.Keys[index]
	child.Childes[0] = left.Childes[left.N]
	child.N++

	node.Keys[index] = left.Keys[left.N]
	left.Keys[left.N], left.Childes[left.N] = 0, nil
	left.N--
}

func (node *bTreeNode) borrowFromRight(index int) {
	child, right := node.Childes[index], node.Childes[index+1]
	child.N++
	child.Keys[child.N] = node.Keys[index+1]
	child.Childes[child.N] = right.Childes[0]

	node.Keys[index+1] = right.Keys[1]
	copy(right.Keys[1:right.N], right.Keys[2:right.N+1])
	copy(right.Childes[:right.N], right.Childes[1:right.N+1])
	right.Keys[right.N], right.Childes[right.N] = 0, nil
	right.N--
}
