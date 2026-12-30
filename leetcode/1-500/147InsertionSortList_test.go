package leetcode

import "testing"

func TestInsertionSortList(t *testing.T) {
	requireListValues(t, insertionSortList(listFromValues(4, 2, 1, 3)), 1, 2, 3, 4)
	requireListValues(t, insertionSortList(listFromValues(-1, 5, 3, 3, 0)), -1, 0, 3, 3, 5)
	requireListValues(t, insertionSortList(nil))
}
