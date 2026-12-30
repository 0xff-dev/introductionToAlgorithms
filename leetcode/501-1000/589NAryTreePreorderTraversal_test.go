package leetcode

import "testing"

func TestNAryPreorder(t *testing.T) {
	tree := &NaryNode{
		Val: 1,
		Children: []*NaryNode{
			{
				Val: 3,
				Children: []*NaryNode{
					{
						Val: 5,
					},
					{
						Val: 6,
					},
				},
			},
			{
				Val: 2,
			},
			{
				Val: 4,
			},
		},
	}

	nodes := nAryPreorder(tree)
	t.Logf("%v", nodes)
}
