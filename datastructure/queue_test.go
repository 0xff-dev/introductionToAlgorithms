package datastructure

import "testing"

func TestQueue(t *testing.T) {
	q := NewQueue()
	if !q.Empty() || q.Peek() != nil || q.Dequeue() != nil {
		t.Fatal("a new queue should be empty")
	}

	first, second := &treeNode{Data: 1}, &treeNode{Data: 2}
	q.Enqueue(first)
	q.Enqueue(second)
	if q.Peek() != first || q.Dequeue() != first || q.Dequeue() != second || !q.Empty() {
		t.Fatal("queue should return nodes in insertion order")
	}

	q.Enqueue(second)
	if q.Dequeue() != second || !q.Empty() {
		t.Fatal("queue should accept more nodes after being emptied")
	}
}
