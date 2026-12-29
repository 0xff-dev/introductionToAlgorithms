package leetcode

import "testing"

func TestCopyRandomList(t *testing.T) {
	one := &Node{Val: 1, Next: nil, Random: nil}
	two := &Node{Val: 2, Next: nil, Random: nil}
	one.Next, one.Random = two, two
	two.Random = two
	head := copyRandomList(one)
	head.Dis()

	twoHead := copyRandomList(two)
	twoHead.Dis()
}
