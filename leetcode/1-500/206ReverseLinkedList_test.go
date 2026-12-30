package leetcode

import "testing"

func TestReverseLinkedList(t *testing.T) {
	requireListValues(t, reverseList(listFromValues(1, 2, 3)), 3, 2, 1)
	requireListValues(t, reverseList(listFromValues(1)), 1)
	requireListValues(t, reverseList(nil))
}
