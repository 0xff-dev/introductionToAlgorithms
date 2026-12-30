package leetcode

import "testing"

func TestRemoveNthFromEnd(t *testing.T) {
	requireListValues(t, removeNthFromEnd(listFromValues(1, 2, 3, 4, 5), 2), 1, 2, 3, 5)
	requireListValues(t, removeNthFromEnd(listFromValues(1, 2), 2), 2)
	requireListValues(t, removeNthFromEnd(listFromValues(1), 1))
}
