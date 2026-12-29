package leetcode

import "testing"

func TestSwapPairs(t *testing.T) {
	var l *ListNode
	t.Log("nil link list")
	head := swapPairs(l)
	head.Dis()

	t.Logf("single link node")
	l = &ListNode{Val: 1, Next: nil}
	head = swapPairs(l)
	head.Dis()

	t.Logf("two nodes")
	l = &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: nil}}
	head = swapPairs(l)
	head.Dis()

	t.Logf("three nodes")
	l = &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: &ListNode{Val: 3, Next: nil}}}
	head = swapPairs(l)
	head.Dis()

	t.Logf("four nodes")
	l = &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: &ListNode{Val: 3, Next: &ListNode{Val: 4, Next: nil}}}}
	head = swapPairs(l)
	head.Dis()

	t.Logf("five nodes")
	l = &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: &ListNode{Val: 3, Next: &ListNode{Val: 4, Next: &ListNode{Val: 5, Next: nil}}}}}
	head = swapPairs(l)
	head.Dis()

	t.Logf("six nodes")
	l = &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: &ListNode{Val: 3, Next: &ListNode{Val: 4, Next: &ListNode{Val: 5, Next: &ListNode{Val: 6, Next: nil}}}}}}
	head = swapPairs(l)
	head.Dis()
}
