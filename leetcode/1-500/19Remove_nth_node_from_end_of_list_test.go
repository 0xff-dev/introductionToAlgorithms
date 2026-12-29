package leetcode

import "testing"

func TestRemoveNthFromEnd(t *testing.T) {
	for end := 1; end <= 5; end++ {
		l := &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: &ListNode{Val: 3, Next: &ListNode{Val: 4, Next: &ListNode{Val: 5, Next: nil}}}}}
		head := removeNthFromEnd(l, end)
		t.Logf("loop[%d]------", end)
		head.Dis()
	}

	t.Logf("single node[%d]", 1)
	singleNode := &ListNode{Val: 1, Next: nil}
	head := removeNthFromEnd(singleNode, 1)
	head.Dis()
}
