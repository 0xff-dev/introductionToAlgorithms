package leetcode

import "testing"

func TestReverseBetween(t *testing.T) {
	requireListValues(t, reverseBetween(listFromValues(1, 2, 3, 4, 5), 2, 4), 1, 4, 3, 2, 5)
	requireListValues(t, reverseBetween(listFromValues(1, 2, 3), 1, 3), 3, 2, 1)
	requireListValues(t, reverseBetween(listFromValues(1), 1, 1), 1)
}
