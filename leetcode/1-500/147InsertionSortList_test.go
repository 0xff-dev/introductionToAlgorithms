package leetcode

import "testing"

func TestInsertionSortList(t *testing.T) {
	l := &ListNode{Val: 4, Next: &ListNode{Val: 2, Next: &ListNode{Val: 1, Next: &ListNode{Val: 3, Next: nil}}}}
	head := insertionSortList(l)
	head.Dis()
	l = &ListNode{Val: -1, Next: &ListNode{Val: 5, Next: &ListNode{Val: 3, Next: &ListNode{Val: 4, Next: &ListNode{Val: 0, Next: nil}}}}}
	head = insertionSortList(l)
	head.Dis()

	if head = insertionSortList(nil); head != nil {
		t.Fatalf("shoule return nil")
	}
	l = &ListNode{Val: 7, Next: &ListNode{Val: 1, Next: nil}}
	head = insertionSortList(l)
	head.Dis()

}
