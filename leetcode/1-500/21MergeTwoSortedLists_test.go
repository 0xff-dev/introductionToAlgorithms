package leetcode

import "testing"

func TestMergeTwoLists(t *testing.T) {
	requireListValues(t, mergeTwoLists(listFromValues(1, 2, 4), listFromValues(1, 3, 4)), 1, 1, 2, 3, 4, 4)
	requireListValues(t, mergeTwoLists(nil, listFromValues(0)), 0)
	requireListValues(t, mergeTwoLists(nil, nil))
}
