package leetcode

import "testing"

func TestMyQueue(t *testing.T) {
	queue := Constructor232()
	if !queue.Empty() {
		t.Fatal("a new queue should be empty")
	}
	queue.Push(1)
	queue.Push(2)
	if front := queue.Peek(); front != 1 {
		t.Fatalf("Peek = %d, want 1", front)
	}
	if popped := queue.Pop(); popped != 1 {
		t.Fatalf("Pop = %d, want 1", popped)
	}
	queue.Push(3)
	if second, third := queue.Pop(), queue.Pop(); second != 2 || third != 3 || !queue.Empty() {
		t.Fatalf("popped (%d, %d), want (2, 3) followed by an empty queue", second, third)
	}
}
