package leetcode

import "testing"

func TestOddEvenList(t *testing.T) {
	l := &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: &ListNode{Val: 3, Next: &ListNode{Val: 4, Next: &ListNode{Val: 5, Next: nil}}}}}
	head := oddEvenList(l)
	head.Dis()
	l = &ListNode{Val: 2, Next: &ListNode{Val: 1, Next: &ListNode{Val: 3, Next: &ListNode{Val: 5, Next: &ListNode{Val: 6, Next: &ListNode{Val: 4, Next: &ListNode{Val: 7, Next: nil}}}}}}}
	head = oddEvenList(l)
	head.Dis()
	if head = oddEvenList(nil); head != nil {
		t.Fatalf("should return nil")
	}

	l = &ListNode{Val: 1, Next: nil}
	head = oddEvenList(l)
	head.Dis()

	l = &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: nil}}
	head = oddEvenList(l)
	head.Dis()

	l = &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: &ListNode{Val: 3, Next: nil}}}
	head = oddEvenList(l)
	head.Dis()

	l = &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: &ListNode{Val: 3, Next: &ListNode{Val: 4, Next: nil}}}}
	head = oddEvenList(l)
	head.Dis()
}
