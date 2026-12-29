package datastructure

import (
	"math/rand"
	"slices"
	"testing"
)

func TestRBTreeDelete(t *testing.T) {
	random := rand.New(rand.NewSource(1))
	for _, insertions := range [][]int{
		{1},
		{1, 2},
		{2, 1},
		{10, 12, 11, 15, 2},
		random.Perm(128),
		random.Perm(256),
	} {
		tree := NewRBTree()
		want := make([]int, 0, len(insertions))
		for _, value := range insertions {
			tree.Insert(value)
			want = append(want, value)
			slices.Sort(want)
			checkRBTree(t, tree, want)
		}
		deletions := slices.Clone(insertions)
		random.Shuffle(len(deletions), func(i, j int) { deletions[i], deletions[j] = deletions[j], deletions[i] })
		for _, value := range deletions {
			node := tree.Root.Search(value)
			if node == nil {
				t.Fatalf("missing value %d before deletion", value)
			}
			tree.Delete(node)
			i, _ := slices.BinarySearch(want, value)
			want = slices.Delete(want, i, i+1)
			checkRBTree(t, tree, want)
		}
	}
}

func checkRBTree(t *testing.T, tree *RBTree, want []int) {
	t.Helper()
	if tree.Root != nil && tree.Root.Color == RED {
		t.Fatal("red-black tree root is red")
	}
	got := make([]int, 0, len(want))
	visited := make(map[*treeNode]bool)
	var walk func(*treeNode, *treeNode) int
	walk = func(node, parent *treeNode) int {
		if node == nil {
			return 1
		}
		if visited[node] || node.Parent != parent {
			t.Fatalf("invalid parent link or cycle at %d", node.Value())
		}
		visited[node] = true
		if node.Color == RED && parent != nil && parent.Color == RED {
			t.Fatalf("consecutive red nodes at %d", node.Value())
		}
		left := walk(node.Left, node)
		got = append(got, node.Value())
		right := walk(node.Right, node)
		if left != right {
			t.Fatalf("unequal black height at %d: %d and %d", node.Value(), left, right)
		}
		if node.Color == BLACk {
			return left + 1
		}
		return left
	}
	walk(tree.Root, nil)
	if !slices.Equal(got, want) {
		t.Fatalf("in-order traversal = %v, want %v", got, want)
	}
}
