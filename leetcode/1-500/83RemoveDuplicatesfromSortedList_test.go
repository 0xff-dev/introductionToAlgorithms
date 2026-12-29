package leetcode

import "testing"

func TestDeleteDuplicates1(t *testing.T) {
	list := &ListNode{Val: 1, Next: &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: nil}}}
	head := deleteDuplicates1(list)
	head.Dis()

	list = &ListNode{Val: 1, Next: &ListNode{Val: 1, Next: &ListNode{Val: 1, Next: nil}}}
	head = deleteDuplicates1(list)
	head.Dis()

	list = &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: &ListNode{Val: 3, Next: nil}}}
	head = deleteDuplicates1(list)
	head.Dis()

	list = &ListNode{Val: 1, Next: &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: &ListNode{Val: 3, Next: &ListNode{Val: 3, Next: nil}}}}}
	head = deleteDuplicates1(list)
	head.Dis()
}
