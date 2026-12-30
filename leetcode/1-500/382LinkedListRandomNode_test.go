package leetcode

import "testing"

func TestLinkedListRandomNode(t *testing.T) {
	single := Constructor382(&ListNode{Val: 5})
	if got := single.GetRandom(); got != 5 {
		t.Fatalf("GetRandom on a singleton = %d, want 5", got)
	}
	multiple := Constructor382(&ListNode{Val: -2, Next: &ListNode{Val: 4}})
	for range 12 {
		if got := multiple.GetRandom(); got != -2 && got != 4 {
			t.Fatalf("GetRandom returned %d, which is outside the list", got)
		}
	}
}
