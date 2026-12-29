package leetcode

import "testing"

func TestRemoveElements(t *testing.T) {
	list := &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: &ListNode{Val: 6, Next: &ListNode{Val: 3, Next: &ListNode{Val: 4, Next: &ListNode{Val: 5, Next: &ListNode{Val: 6, Next: nil}}}}}}}
	r := removeElements(list, 6)
	r.Dis()

	list = &ListNode{Val: 7, Next: &ListNode{Val: 7, Next: &ListNode{Val: 7, Next: nil}}}
	r = removeElements(list, 7)
	if r != nil {
		r.Dis()
		t.Fatalf("expect nil")
	}

	list = &ListNode{Val: 7, Next: nil}
	if r = removeElements(list, 7); r != nil {
		t.Fatalf("expect nil")
	}

	list = &ListNode{Val: 7, Next: nil}
	if r = removeElements(list, 8); r != nil {
		r.Dis()
	}

}
