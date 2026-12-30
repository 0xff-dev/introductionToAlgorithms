package leetcode

import "testing"

func TestRemoveElements(t *testing.T) {
	requireListValues(t, removeElements(listFromValues(1, 2, 6, 3, 4, 5, 6), 6), 1, 2, 3, 4, 5)
	requireListValues(t, removeElements(listFromValues(7, 7), 7))
	requireListValues(t, removeElements(nil, 1))
}
