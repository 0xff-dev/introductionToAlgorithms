package leetcode

import "testing"

func TestDeleteDuplicates(t *testing.T) {
	requireListValues(t, deleteDuplicates1(listFromValues(1, 1, 2, 3, 3)), 1, 2, 3)
	requireListValues(t, deleteDuplicates1(listFromValues(1, 1)), 1)
	requireListValues(t, deleteDuplicates1(nil))
}
