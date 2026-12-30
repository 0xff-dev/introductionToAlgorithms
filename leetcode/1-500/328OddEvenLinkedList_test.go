package leetcode

import "testing"

func TestOddEvenList(t *testing.T) {
	requireListValues(t, oddEvenList(listFromValues(1, 2, 3, 4, 5)), 1, 3, 5, 2, 4)
	requireListValues(t, oddEvenList(listFromValues(2, 1, 3, 5, 6, 4, 7)), 2, 3, 6, 7, 1, 5, 4)
	requireListValues(t, oddEvenList(nil))
}
