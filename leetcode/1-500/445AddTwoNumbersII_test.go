package leetcode

import "testing"

func TestGetListIntArray(t *testing.T) {
	l := &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: &ListNode{Val: 3, Next: nil}}}
	array := make([]int, 0)
	getListIntArray(l, &array)
	t.Log(array)
}

func TestAddTwoNumbers1(t *testing.T) {
	l := &ListNode{Val: 7, Next: &ListNode{Val: 2, Next: &ListNode{Val: 4, Next: &ListNode{Val: 3, Next: nil}}}}
	l2 := &ListNode{Val: 5, Next: &ListNode{Val: 6, Next: &ListNode{Val: 4, Next: nil}}}
	head := addTwoNumbers1(l, l2)
	head.Dis()
	head = addTwoNumbers1(l2, l)
	head.Dis()
	head = addTwoNumbers1(nil, l2)
	head.Dis()
	head = addTwoNumbers1(l, nil)
	head.Dis()
	if head = addTwoNumbers1(nil, nil); head != nil {
		t.Fatalf("should return nil pointer")
	}

	l = &ListNode{Val: 1, Next: nil}
	l2 = &ListNode{Val: 3, Next: nil}
	head = addTwoNumbers1(l, l2)
	head.Dis()

}
