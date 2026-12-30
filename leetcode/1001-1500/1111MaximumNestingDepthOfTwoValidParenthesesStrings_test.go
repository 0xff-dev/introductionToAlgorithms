package leetcode

import "testing"

func TestMaxDepthAfterSplit(t *testing.T) {
	for _, sequence := range []string{"()", "((()))", "()(())()", "(()(()))"} {
		got := maxDepthAfterSplit(sequence)
		if len(got) != len(sequence) {
			t.Fatalf("split %q = %v, wrong length", sequence, got)
		}
		var depth, maximum [2]int
		whole, deepest := 0, 0
		for i, group := range got {
			if group < 0 || group > 1 {
				t.Fatalf("split %q assigned index %d to group %d", sequence, i, group)
			}
			if sequence[i] == '(' {
				whole++
				depth[group]++
				deepest = max(deepest, whole)
				maximum[group] = max(maximum[group], depth[group])
			} else {
				whole--
				depth[group]--
				if depth[group] < 0 {
					t.Fatalf("split %q = %v, group closes before it opens", sequence, got)
				}
			}
		}
		if depth != [2]int{} || max(maximum[0], maximum[1]) != (deepest+1)/2 {
			t.Errorf("split %q = %v, depths = %v, want balanced groups of maximum depth %d",
				sequence, got, maximum, (deepest+1)/2)
		}
	}
}
