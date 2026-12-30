package datastructure

import "testing"

func TestStack(t *testing.T) {
	stack := NewStack()
	if node, err := stack.Pop(); node != nil || err == nil {
		t.Fatal("popping an empty stack should return an error")
	}
	first, second := &treeNode{Data: 1}, &treeNode{Data: 2}
	stack.Push(first)
	stack.Push(second)
	if node, err := stack.Top(); node != second || err != nil {
		t.Fatal("top should return the last pushed node")
	}
	for _, want := range []*treeNode{second, first} {
		if node, err := stack.Pop(); node != want || err != nil {
			t.Fatalf("Pop = (%v, %v), want (%v, nil)", node, err, want)
		}
	}
	if !stack.Empty() {
		t.Fatal("stack should be empty after the last pop")
	}
}
