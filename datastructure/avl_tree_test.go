package datastructure

import (
	"math/rand"
	"slices"
	"testing"
)

func TestAVLTree(t *testing.T) {
	tree := NewAVLTree()
	random := rand.New(rand.NewSource(17))
	var want []int
	for step := range 1000 {
		value := random.Intn(200) - 100
		index, present := slices.BinarySearch(want, value)
		if random.Intn(2) == 0 {
			tree.Insert(value)
			if !present {
				want = slices.Insert(want, index, value)
			}
		} else {
			tree.Delete(value)
			if present {
				want = slices.Delete(want, index, index+1)
			}
		}
		if got := tree.Root.InOrder(); !slices.Equal(got, want) {
			t.Fatalf("step %d: AVL contents = %v, want %v", step, got, want)
		}
		checkAVLHeight(t, tree.Root)
	}
}

func checkAVLHeight(t *testing.T, node *treeNode) int {
	t.Helper()
	if node == nil {
		return 0
	}

	left, right := checkAVLHeight(t, node.Left), checkAVLHeight(t, node.Right)
	height := max(left, right) + 1
	if node.Height != height || left-right > 1 || right-left > 1 {
		t.Fatalf("node %d: stored height %d, child heights %d and %d", node.Value(), node.Height, left, right)
	}
	return height
}
