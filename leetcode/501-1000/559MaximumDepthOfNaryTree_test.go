package leetcode

import "testing"

func TestMaxDepthNaryTree(t *testing.T) {
	wide := &NaryNode{Val: 1, Children: []*NaryNode{
		{Val: 2},
		{Val: 3, Children: []*NaryNode{{Val: 5}, {Val: 6, Children: []*NaryNode{{Val: 7}}}}},
		{Val: 4},
	}}
	for _, test := range []struct {
		root *NaryNode
		want int
	}{{nil, 0}, {&NaryNode{Val: 1}, 1}, {wide, 4}} {
		if got := maxDepth559(test.root); got != test.want {
			t.Errorf("depth = %d, want %d", got, test.want)
		}
	}
}
