package leetcode

import "testing"

func TestRotateRight(t *testing.T) {
	requireListValues(t, rotateRight(listFromValues(1, 2, 3, 4, 5), 2), 4, 5, 1, 2, 3)
	requireListValues(t, rotateRight(listFromValues(0, 1, 2), 4), 2, 0, 1)
	requireListValues(t, rotateRight(listFromValues(1, 2), 2), 1, 2)
	requireListValues(t, rotateRight(nil, 50))
}
