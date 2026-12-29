package leetcode

import "testing"

func TestReverseKGroup(t *testing.T) {
	l := &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: &ListNode{Val: 3, Next: &ListNode{Val: 4, Next: &ListNode{Val: 5, Next: nil}}}}}
	r := reverseKGroup(l, 2)
	r.Dis()

	l = &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: &ListNode{Val: 3, Next: &ListNode{Val: 4, Next: &ListNode{Val: 5, Next: nil}}}}}
	r = reverseKGroup(l, 1)
	r.Dis()

	l = &ListNode{Val: 1, Next: nil}
	r = reverseKGroup(l, 2)
	r.Dis()
}
