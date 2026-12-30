package leetcode

import (
	"slices"
	"testing"
)

func TestWiggleSort(t *testing.T) {
	for _, input := range [][]int{{1}, {1, 5, 1, 1, 6, 4}, {1, 3, 2, 2, 3, 1}, {4, 5, 5, 6}} {
		got := slices.Clone(input)
		wiggleSort(got)
		for i := 1; i < len(got); i++ {
			if (i%2 == 1 && got[i-1] >= got[i]) || (i%2 == 0 && got[i-1] <= got[i]) {
				t.Fatalf("wiggleSort(%v) = %v, invalid order at index %d", input, got, i)
			}
		}
		want := slices.Clone(input)
		slices.Sort(want)
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Fatalf("wiggleSort changed the input multiset: %v, want %v", got, want)
		}
	}
}
