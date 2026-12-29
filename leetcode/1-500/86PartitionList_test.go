package leetcode

import "testing"

func TestPartition(t *testing.T) {
	list := &ListNode{Val: 1, Next: &ListNode{Val: 4, Next: &ListNode{Val: 3, Next: &ListNode{Val: 2, Next: &ListNode{Val: 5, Next: &ListNode{Val: 2, Next: nil}}}}}}
	head := partition(list, 3)
	head.Dis()

	list = &ListNode{Val: 2, Next: &ListNode{Val: 1, Next: nil}}
	head = partition(list, 2)
	head.Dis()

	list = &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: &ListNode{Val: 3, Next: nil}}}
	head = partition(list, 4)
	head.Dis()

	head = partition(list, 0)
	head.Dis()
}
