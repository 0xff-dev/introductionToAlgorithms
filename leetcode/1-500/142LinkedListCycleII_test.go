package leetcode

import "testing"

func TestDetectCycle(t *testing.T) {
	one := &ListNode{Val: 1, Next: nil}
	two := &ListNode{Val: 2, Next: one}
	one.Next = two
	cyclePoint := detectCycle(one)
	if cyclePoint == nil {
		t.Fatalf("has cycle, point value is: %d", one.Val)
	}

	t.Logf("find cycle point value is: %d", cyclePoint.Val)

	one = &ListNode{Val: 3, Next: nil}
	two = &ListNode{Val: 2, Next: nil}
	three := &ListNode{Val: 0, Next: &ListNode{Val: 4, Next: two}}
	two.Next = three
	one.Next = two
	cyclePoint = detectCycle(one)
	if cyclePoint == nil {
		t.Fatalf("has cycle, point value is: %d", two.Val)
	}
	t.Logf("find cycle point value is: %d", cyclePoint.Val)

	one = &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: &ListNode{Val: 3, Next: &ListNode{Val: 4, Next: nil}}}}
	if cyclePoint = detectCycle(one); cyclePoint != nil {
		t.Fatalf("list 1234 don't have cycle.")
	}
}
