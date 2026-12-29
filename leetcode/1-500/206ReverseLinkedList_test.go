package leetcode

import "testing"

func TestReverseLinkedList(t *testing.T) {
	list := &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: &ListNode{Val: 3, Next: nil}}}
	list.Dis()
	newHead := reverseList(list)
	newHead.Dis()

	list = &ListNode{Val: 1, Next: nil}
	list.Dis()
	newHead = reverseList(list)
	newHead.Dis()

	list = &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: nil}}
	list.Dis()
	newHead = reverseList(list)
	newHead.Dis()
}
