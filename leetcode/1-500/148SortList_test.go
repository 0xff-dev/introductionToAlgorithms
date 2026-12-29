package leetcode

import "testing"

func TestSortList(t *testing.T) {
	list := &ListNode{Val: 4, Next: &ListNode{Val: 2, Next: &ListNode{Val: 1, Next: &ListNode{Val: 3, Next: nil}}}}
	head := sortList(list)
	head.Dis()

	list = &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: nil}}
	head = sortList(list)
	head.Dis()

	list = &ListNode{Val: 1, Next: nil}
	head = sortList(list)
	head.Dis()

	list = &ListNode{Val: 18, Next: &ListNode{Val: 1, Next: &ListNode{Val: 1324, Next: &ListNode{Val: 89, Next: &ListNode{Val: 135, Next: &ListNode{Val: 10, Next: nil}}}}}}
	head = sortList(list)
	head.Dis()

	if head = sortList(nil); head != nil {
		t.Fail()
	}
}
