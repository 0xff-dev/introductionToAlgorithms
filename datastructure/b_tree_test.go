package datastructure

import (
	"math/rand"
	"slices"
	"testing"
)

func TestBTreeInsert(t *testing.T) {
	tree := BTree{}
	testNums := []int{100, 34, 78, 234, 16, 72384, 77, 123, 7878, 643, 1273, 5782, 12, 1, 0, 346, 73842, 669, 400, 25, 189, 132, 3743, 1237, 7989, 12378, 78, 818, 623, 634832, 90, 6474, 1234, 7873}
	for i := 0; i < len(testNums); i++ {
		tree.Insert(testNums[i])
	}
	for _, key := range testNums {
		if !tree.Contains(key) {
			t.Errorf("missing inserted key %d", key)
		}
	}
	if tree.Contains(-3) {
		t.Fatal("an uninserted key was found")
	}
}

func TestBTreeUpdates(t *testing.T) {
	var tree BTree
	var want []int
	tree.Delete(0)
	random := rand.New(rand.NewSource(2))
	for range 1000 {
		key := random.Intn(200) - 100
		index, present := slices.BinarySearch(want, key)
		if random.Intn(3) != 0 {
			tree.Insert(key)
			want = slices.Insert(want, index, key)
			present = true
		} else {
			tree.Delete(key)
			if present {
				want = slices.Delete(want, index, index+1)
				present = index < len(want) && want[index] == key
			}
		}
		if tree.Contains(key) != present {
			t.Fatalf("search for %d disagrees with the reference", key)
		}
		checkBTree(t, tree.Root, want)
	}

	keys := slices.Clone(want)
	random.Shuffle(len(keys), func(i, j int) { keys[i], keys[j] = keys[j], keys[i] })
	for _, key := range keys {
		tree.Delete(key)
		index, _ := slices.BinarySearch(want, key)
		want = slices.Delete(want, index, index+1)
		checkBTree(t, tree.Root, want)
	}
	if !tree.Root.Leaf || tree.Root.N != 0 {
		t.Fatal("deleting all keys should leave one empty leaf")
	}
}

func checkBTree(test *testing.T, root *bTreeNode, want []int) {
	test.Helper()
	var got []int
	leafDepth := -1
	var walk func(*bTreeNode, int)
	walk = func(node *bTreeNode, depth int) {
		if node == nil || node.N > 2*t-1 || (depth > 0 && node.N < t-1) {
			test.Fatalf("invalid node depth %d: %v", depth, node)
		}
		if node.Leaf {
			if leafDepth != -1 && depth != leafDepth {
				test.Fatalf("leaf depths differ: %d and %d", depth, leafDepth)
			}
			leafDepth = depth
			got = append(got, node.Keys[1:node.N+1]...)
			return
		}
		for i := 0; i <= node.N; i++ {
			walk(node.Children[i], depth+1)
			if i < node.N {
				got = append(got, node.Keys[i+1])
			}
		}
	}
	if root != nil {
		walk(root, 0)
	}
	if !slices.Equal(got, want) {
		test.Fatalf("B-tree traversal differs from the reference\ngot:  %v\nwant: %v", got, want)
	}
}
