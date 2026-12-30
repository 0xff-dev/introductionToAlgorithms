package leetcode

import "testing"

func TestPartitionList(t *testing.T) {
	requireListValues(t, partition(listFromValues(1, 4, 3, 2, 5, 2), 3), 1, 2, 2, 4, 3, 5)
	requireListValues(t, partition(listFromValues(2, 1), 2), 1, 2)
	requireListValues(t, partition(nil, 2))
}
