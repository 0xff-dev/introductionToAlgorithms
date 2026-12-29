package leetcode

import "testing"

func TestRotateRight(t *testing.T) {
	var l *ListNode
	t.Log("nil link list")
	head := rotateRight(l, 1)
	head.Dis()

	t.Logf("single link node")
	l = &ListNode{Val: 1, Next: nil}
	head = rotateRight(l, 2)
	head.Dis()

	t.Logf("two nodes")
	for idx := 0; idx <= 2; idx++ {
		l = &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: nil}}
		t.Logf("[%d]\n", idx)
		head = rotateRight(l, idx)
		head.Dis()
	}

	t.Logf("three nodes")
	for idx := 0; idx <= 3; idx++ {
		l = &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: &ListNode{Val: 3, Next: nil}}}
		t.Logf("[%d]\n", idx)
		head = rotateRight(l, idx)
		head.Dis()
	}

	t.Logf("four nodes")
	for idx := 0; idx <= 4; idx++ {
		l = &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: &ListNode{Val: 3, Next: &ListNode{Val: 4, Next: nil}}}}
		t.Logf("[%d]\n", idx)
		head = rotateRight(l, idx)
		head.Dis()
	}

	t.Logf("five nodes")
	for idx := 0; idx <= 5; idx++ {
		l = &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: &ListNode{Val: 3, Next: &ListNode{Val: 4, Next: &ListNode{Val: 5, Next: nil}}}}}
		t.Logf("[%d]\n", idx)
		head = rotateRight(l, idx)
		head.Dis()
	}

	t.Logf("six nodes")
	for idx := 0; idx <= 10; idx++ {
		l = &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: &ListNode{Val: 3, Next: &ListNode{Val: 4, Next: &ListNode{Val: 5, Next: &ListNode{Val: 6, Next: nil}}}}}}
		t.Logf("[%d]\n", idx)
		head = rotateRight(l, idx)
		head.Dis()
	}

}
