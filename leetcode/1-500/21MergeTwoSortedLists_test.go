package leetcode

import "testing"

func TestMergeTwoLists(t *testing.T) {
	l1, l2 := &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: &ListNode{Val: 4, Next: nil}}}, &ListNode{Val: 1, Next: &ListNode{Val: 3, Next: &ListNode{Val: 4, Next: nil}}}
	r := mergeTwoLists(l1, l2)
	r.Dis()

	l1, l2 = nil, nil
	r = mergeTwoLists(l1, l2)
	if r != nil {
		t.Fatal("should return nil")
	}
	l1, l2 = nil, &ListNode{Val: 1, Next: nil}
	r = mergeTwoLists(l1, l2)
	r.Dis()
}
