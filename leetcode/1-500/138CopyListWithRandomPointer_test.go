package leetcode

import "testing"

func TestCopyRandomList(t *testing.T) {
	if got := copyRandomList(nil); got != nil {
		t.Fatal("copy of a nil list must be nil")
	}
	second := &Node{Val: 2}
	first := &Node{Val: 1, Next: second, Random: second}
	second.Random = second

	copyFirst := copyRandomList(first)
	if copyFirst == nil || copyFirst == first || copyFirst.Val != first.Val {
		t.Fatal("the head should be copied with its value")
	}
	copySecond := copyFirst.Next
	if copySecond == nil || copySecond == second || copySecond.Val != second.Val || copySecond.Next != nil ||
		copyFirst.Random != copySecond || copySecond.Random != copySecond {
		t.Fatal("the copy should preserve next and random links while using new nodes")
	}
	if first.Next != second || first.Random != second || second.Random != second || second.Next != nil {
		t.Fatal("copying should preserve the input list")
	}
}
