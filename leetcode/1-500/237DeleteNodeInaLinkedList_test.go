package leetcode

import "testing"

func TestDeleteNode1(t *testing.T) {
	head := &ListNode{Val: 4, Next: nil}
	del := &ListNode{Val: 5, Next: &ListNode{Val: 1, Next: &ListNode{Val: 9, Next: nil}}}
	head.Next = del
	deleteNode1(del)
	head.Dis()
}
