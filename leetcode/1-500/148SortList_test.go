package leetcode

import "testing"

func TestSortList(t *testing.T) {
	requireListValues(t, sortList(listFromValues(4, 2, 1, 3)), 1, 2, 3, 4)
	requireListValues(t, sortList(listFromValues(-1, 5, 3, 3, 0)), -1, 0, 3, 3, 5)
	requireListValues(t, sortList(nil))
}
