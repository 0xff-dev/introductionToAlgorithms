package leetcode

import "testing"

func TestDeleteLinkedListNode(t *testing.T) {
	head := listFromValues(4, 5, 1, 9)
	deleteNode1(head.Next)
	requireListValues(t, head, 4, 1, 9)
	deleteNode1(head)
	requireListValues(t, head, 1, 9)
}
