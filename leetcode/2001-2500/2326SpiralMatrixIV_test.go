package leetcode

import (
	"reflect"
	"testing"
)

func TestSpiralMatrix(t *testing.T) {
	m, n, head := 3, 5, &ListNode{Val: 3, Next: &ListNode{Val: 0, Next: &ListNode{Val: 2, Next: &ListNode{Val: 6, Next: &ListNode{Val: 8, Next: &ListNode{Val: 1, Next: &ListNode{Val: 7, Next: &ListNode{Val: 9, Next: &ListNode{Val: 4, Next: &ListNode{Val: 2, Next: &ListNode{Val: 5, Next: &ListNode{Val: 5, Next: &ListNode{Val: 0, Next: nil}}}}}}}}}}}}}
	exp := [][]int{
		{3, 0, 2, 6, 8},
		{5, 0, -1, -1, 1},
		{5, 2, 4, 9, 7},
	}
	if r := spiralMatrix(m, n, head); !reflect.DeepEqual(exp, r) {
		t.Fatalf("expect %v get %v", exp, r)
	}
	m, n, head = 1, 4, &ListNode{Val: 0, Next: &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: nil}}}
	exp = [][]int{
		{0, 1, 2, -1},
	}
	if r := spiralMatrix(m, n, head); !reflect.DeepEqual(exp, r) {
		t.Fatalf("expect %v get %v", exp, r)
	}
}
