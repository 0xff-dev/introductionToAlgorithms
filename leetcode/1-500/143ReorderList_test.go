package leetcode

import "testing"

func TestReorderList(t *testing.T) {
	even := listFromValues(1, 2, 3, 4)
	reorderList(even)
	requireListValues(t, even, 1, 4, 2, 3)

	odd := listFromValues(1, 2, 3, 4, 5)
	reorderList(odd)
	requireListValues(t, odd, 1, 5, 2, 4, 3)
}
