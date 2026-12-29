package leetcode

import "testing"

func TestIsPalindrome(t *testing.T) {
	list := &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: &ListNode{Val: 2, Next: &ListNode{Val: 1, Next: nil}}}}
	if !isPalindrome(list) {
		t.Fatalf("expect true get false")
	}

	list = &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: nil}}
	if isPalindrome(list) {
		t.Fatalf("expect false get true")
	}

	list = &ListNode{Val: 1, Next: nil}
	if !isPalindrome(list) {
		t.Fatalf("expect true get false")
	}
}
