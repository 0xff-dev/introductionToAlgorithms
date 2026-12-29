package leetcode

import "testing"

func TestIsSubPath(t *testing.T) {
	tree := &TreeNode{
		Val: 1,
		Left: &TreeNode{
			Val:  4,
			Left: nil,
			Right: &TreeNode{
				Val: 2,
				Left: &TreeNode{
					Val:   1,
					Left:  nil,
					Right: nil,
				},
			},
		},
		Right: &TreeNode{
			Val: 4,
			Left: &TreeNode{
				Val: 2,
				Left: &TreeNode{
					Val:   6,
					Left:  nil,
					Right: nil,
				},
				Right: &TreeNode{
					Val: 8,
					Left: &TreeNode{
						Val:   1,
						Left:  nil,
						Right: nil,
					},
					Right: &TreeNode{
						Val:   3,
						Left:  nil,
						Right: nil,
					},
				},
			},
			Right: nil,
		},
	}
	l := &ListNode{Val: 4, Next: &ListNode{Val: 2, Next: &ListNode{Val: 8, Next: nil}}}
	if !isSubPath(l, tree) {
		t.Fatalf("is subset")
	}

	l = &ListNode{Val: 1, Next: &ListNode{Val: 4, Next: &ListNode{Val: 2, Next: &ListNode{Val: 6, Next: nil}}}}
	if !isSubPath(l, tree) {
		t.Fatalf("is subset")
	}

	l = &ListNode{Val: 1, Next: &ListNode{Val: 4, Next: &ListNode{Val: 2, Next: &ListNode{Val: 6, Next: &ListNode{Val: 8, Next: nil}}}}}
	if isSubPath(l, tree) {
		t.Fatalf("isn't subset")
	}

	tree = &TreeNode{Val: 1, Left: nil, Right: nil}
	if isSubPath(l, tree) {
		t.Fatalf("isn't subset")
	}
}
