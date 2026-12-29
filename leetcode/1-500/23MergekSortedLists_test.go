package leetcode

import "testing"

func TestMergeKLists(t *testing.T) {
	lists := []*ListNode{
		&ListNode{Val: 1, Next: &ListNode{Val: 4, Next: &ListNode{Val: 5, Next: nil}}},
		&ListNode{Val: 1, Next: &ListNode{Val: 3, Next: &ListNode{Val: 4, Next: nil}}},
		&ListNode{Val: 2, Next: &ListNode{Val: 6, Next: nil}},
	}
	newHead := mergeKLists(lists)
	newHead.Dis()

	lists = []*ListNode{
		nil,
	}

	if newHead = mergeKLists(lists); newHead != nil {
		t.Fatalf("expect nil")
	}

	lists = []*ListNode{
		{Val: 1, Next: &ListNode{Val: 2, Next: nil}},
	}
	mergeKLists(lists).Dis()
}
