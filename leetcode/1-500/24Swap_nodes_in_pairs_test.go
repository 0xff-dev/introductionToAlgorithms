package leetcode

import "testing"

func TestSwapPairs(t *testing.T) {
	requireListValues(t, swapPairs(listFromValues(1, 2, 3, 4)), 2, 1, 4, 3)
	requireListValues(t, swapPairs(listFromValues(1, 2, 3)), 2, 1, 3)
	requireListValues(t, swapPairs(listFromValues(1)), 1)
	requireListValues(t, swapPairs(nil))
}
