package list

import "testing"

func TestReverseGroupsFromTail(t *testing.T) {
	list := &listNode{
		Val:  1,
		Next: nil,
	}
	walker := list
	for key := 2; key < 10; key++ {
		node := &listNode{key, nil}
		walker.Next = node
		walker = node
	}
	node := ReverseGroupsFromTail(list, 4)
	for _, want := range []int{1, 5, 4, 3, 2, 9, 8, 7, 6} {
		if node == nil || node.Val != want {
			t.Fatalf("expected next node to contain %d", want)
		}
		node = node.Next
	}
	if node != nil {
		t.Fatal("list contains extra nodes")
	}
}
