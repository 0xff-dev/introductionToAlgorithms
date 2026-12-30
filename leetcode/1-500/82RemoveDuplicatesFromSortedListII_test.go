package leetcode

import "testing"

func TestDeleteDuplicatesII(t *testing.T) {
	requireListValues(t, deleteDuplicates(listFromValues(1, 2, 3, 3, 4, 4, 5)), 1, 2, 5)
	requireListValues(t, deleteDuplicates(listFromValues(1, 1, 1, 2, 3)), 2, 3)
	requireListValues(t, deleteDuplicates(listFromValues(1, 1)))
}
