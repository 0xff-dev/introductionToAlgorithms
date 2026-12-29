package leetcode

import "testing"

func TestReverseBetween(t *testing.T) {
	l := &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: &ListNode{Val: 3, Next: &ListNode{Val: 4, Next: &ListNode{Val: 5, Next: nil}}}}}
	head := reverseBetween(l, 2, 4)
	head.Dis()

	l = &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: &ListNode{Val: 3, Next: &ListNode{Val: 4, Next: &ListNode{Val: 5, Next: nil}}}}}
	head = reverseBetween(l, 1, 5)
	head.Dis()

	l = &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: &ListNode{Val: 3, Next: &ListNode{Val: 4, Next: &ListNode{Val: 5, Next: nil}}}}}
	head = reverseBetween(l, 3, 3)
	head.Dis()

	l = &ListNode{Val: 1, Next: nil}
	head = reverseBetween(l, 1, 1)
	head.Dis()
}
