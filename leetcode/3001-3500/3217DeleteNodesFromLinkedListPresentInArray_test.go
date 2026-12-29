package leetcode

import (
	"reflect"
	"testing"
)

func TestModifiedList(t *testing.T) {
	n, h, e := []int{1, 2, 3}, &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: &ListNode{Val: 3, Next: &ListNode{Val: 4, Next: &ListNode{Val: 5, Next: nil}}}}}, &ListNode{Val: 4, Next: &ListNode{Val: 5, Next: nil}}
	if r := modifiedList(n, h); !reflect.DeepEqual(e, r) {
		t.Fatalf("expect %v get %v", e, r)
	}
	n, h, e = []int{1}, &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: nil}}}}}}, &ListNode{Val: 2, Next: &ListNode{Val: 2, Next: &ListNode{Val: 2, Next: nil}}}
	if r := modifiedList(n, h); !reflect.DeepEqual(e, r) {
		t.Fatalf("expect %v get %v", e, r)
	}
	n, h, e = []int{5}, &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: &ListNode{Val: 3, Next: &ListNode{Val: 4, Next: nil}}}}, &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: &ListNode{Val: 3, Next: &ListNode{Val: 4, Next: nil}}}}
	if r := modifiedList(n, h); !reflect.DeepEqual(e, r) {
		t.Fatalf("expect %v get %v", e, r)
	}
}
