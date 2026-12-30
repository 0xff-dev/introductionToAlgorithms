package leetcode

import "testing"

func TestLevelOrder1(t *testing.T) {
	tree := &NaryNode{
		Val: 1,
		Children: []*NaryNode{
			&NaryNode{
				Val: 3,
				Children: []*NaryNode{
					&NaryNode{Val: 5},
					&NaryNode{Val: 6},
				},
			},
			&NaryNode{Val: 2},
			&NaryNode{Val: 4},
		},
	}

	r := levelOrder1(tree)
	t.Logf("%v", r)
}
