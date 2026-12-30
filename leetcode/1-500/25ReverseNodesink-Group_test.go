package leetcode

import "testing"

func TestReverseKGroup(t *testing.T) {
	requireListValues(t, reverseKGroup(listFromValues(1, 2, 3, 4, 5), 2), 2, 1, 4, 3, 5)
	requireListValues(t, reverseKGroup(listFromValues(1, 2, 3, 4, 5), 3), 3, 2, 1, 4, 5)
	requireListValues(t, reverseKGroup(listFromValues(1, 2), 1), 1, 2)
}
