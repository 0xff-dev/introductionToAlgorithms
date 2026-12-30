package leetcode

import (
	"reflect"
	"testing"
)

func TestLC2807Examples(t *testing.T) {
	tests := []struct {
		head *ListNode
		want *ListNode
	}{
		{
			head: &ListNode{Val: 18, Next: &ListNode{Val: 6, Next: &ListNode{Val: 10, Next: &ListNode{Val: 3, Next: nil}}}},
			want: &ListNode{Val: 18, Next: &ListNode{Val: 6, Next: &ListNode{Val: 6, Next: &ListNode{Val: 2, Next: &ListNode{Val: 10, Next: &ListNode{Val: 1, Next: &ListNode{Val: 3, Next: nil}}}}}}},
		},
		{
			head: &ListNode{Val: 7, Next: nil},
			want: &ListNode{Val: 7, Next: nil},
		},
	}
	for i, test := range tests {
		got := insertGreatestCommonDivisors(test.head)
		if !reflect.DeepEqual(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
