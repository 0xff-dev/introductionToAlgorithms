package leetcode

import "testing"

func TestDeleteDuplicate(t *testing.T) {
	list := &ListNode{Val: 1, Next: &ListNode{Val: 1, Next: &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: &ListNode{Val: 3, Next: nil}}}}}
	head := deleteDuplicates(list)
	head.Dis()

	list = &ListNode{Val: 1, Next: &ListNode{Val: 1, Next: nil}}
	if head = deleteDuplicates(list); head != nil {
		t.Fatalf("should return nil")
	}

	list = &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: &ListNode{Val: 2, Next: &ListNode{Val: 3, Next: nil}}}}
	head = deleteDuplicates(list)
	head.Dis()

	list = &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: &ListNode{Val: 2, Next: nil}}}
	head = deleteDuplicates(list)
	head.Dis()

	list = &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: &ListNode{Val: 2, Next: &ListNode{Val: 3, Next: &ListNode{Val: 3, Next: nil}}}}}
	head = deleteDuplicates(list)
	head.Dis()

	list = &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: &ListNode{Val: 2, Next: &ListNode{Val: 3, Next: &ListNode{Val: 3, Next: &ListNode{Val: 4, Next: nil}}}}}}
	head = deleteDuplicates(list)
	head.Dis()

	list = &ListNode{Val: 1, Next: &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: nil}}}
	head = deleteDuplicates(list)
	head.Dis()

	list = &ListNode{Val: 1, Next: &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: &ListNode{Val: 2, Next: nil}}}}
	if head = deleteDuplicates(list); head != nil {
		t.Fatalf("should return nil")
	}
}
