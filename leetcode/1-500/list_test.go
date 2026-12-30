package leetcode

import "testing"

func listFromValues(values ...int) *ListNode {
	var head *ListNode
	tail := &head
	for _, value := range values {
		*tail = &ListNode{Val: value}
		tail = &(*tail).Next
	}
	return head
}

func requireListValues(t *testing.T, head *ListNode, want ...int) {
	t.Helper()
	for i, value := range want {
		if head == nil {
			t.Fatalf("list ended at index %d, want %v", i, want)
		}
		if head.Val != value {
			t.Fatalf("list value at index %d = %d, want %d", i, head.Val, value)
		}
		head = head.Next
	}
	if head != nil {
		t.Fatalf("list has extra nodes after %v", want)
	}
}
