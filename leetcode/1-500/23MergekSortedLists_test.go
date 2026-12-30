package leetcode

import "testing"

func TestMergeKLists(t *testing.T) {
	requireListValues(t, mergeKLists([]*ListNode{listFromValues(1, 4, 5), listFromValues(1, 3, 4), listFromValues(2, 6)}), 1, 1, 2, 3, 4, 4, 5, 6)
	requireListValues(t, mergeKLists([]*ListNode{nil, listFromValues(0)}), 0)
	requireListValues(t, mergeKLists(nil))
}
