package leetcode

import "testing"

func TestConnect(t *testing.T) {
	tree := &sampleNode{1, &sampleNode{2, nil, nil, nil}, &sampleNode{3, nil, nil, nil}, nil}
	got := connect(tree)
	if got != tree || got.Left.Next != got.Right || got.Right.Next != nil {
		t.Fatal("unexpected next pointers")
	}
}
