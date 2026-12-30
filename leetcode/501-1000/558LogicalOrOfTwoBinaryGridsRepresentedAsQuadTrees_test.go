package leetcode

import "testing"

func TestIntersectQuadTrees(t *testing.T) {
	zero := &QuadNode{IsLeaf: true}
	one := &QuadNode{Val: true, IsLeaf: true}
	left := &QuadNode{TopLeft: one, TopRight: zero, BottomLeft: one, BottomRight: zero}
	right := &QuadNode{TopLeft: zero, TopRight: one, BottomLeft: zero, BottomRight: one}

	if got := intersect(left, right); got == nil || !got.IsLeaf || !got.Val {
		t.Fatal("complementary quadrants should collapse into a true leaf")
	}
	if got := intersect(zero, zero); got == nil || !got.IsLeaf || got.Val {
		t.Fatal("two false leaves should produce a false leaf")
	}
	got := intersect(zero, left)
	if got == nil || got.IsLeaf || got.TopLeft == nil || got.TopRight == nil ||
		got.BottomLeft == nil || got.BottomRight == nil ||
		!got.TopLeft.Val || got.TopRight.Val || !got.BottomLeft.Val || got.BottomRight.Val {
		t.Fatal("OR with a false leaf changed the quadrants")
	}
}
