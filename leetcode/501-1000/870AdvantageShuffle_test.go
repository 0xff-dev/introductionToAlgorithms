package leetcode

import (
	"slices"
	"testing"
)

func TestAdvantageShuffle(t *testing.T) {
	for _, test := range []struct {
		first, second []int
		want          int
	}{
		{[]int{2, 7, 11, 15}, []int{1, 10, 4, 11}, 4},
		{[]int{12, 24, 8, 32}, []int{13, 25, 32, 11}, 3},
		{[]int{2, 2, 5}, []int{2, 2, 2}, 1},
		{[]int{1}, []int{1}, 0},
	} {
		got := advantageCount(slices.Clone(test.first), slices.Clone(test.second))
		sorted, wantSorted := slices.Clone(got), slices.Clone(test.first)
		slices.Sort(sorted)
		slices.Sort(wantSorted)
		if !slices.Equal(sorted, wantSorted) {
			t.Fatalf("result %v is not a permutation of %v", got, test.first)
		}
		wins := 0
		for i, n := range got {
			if n > test.second[i] {
				wins++
			}
		}
		if wins != test.want {
			t.Errorf("%v beats %v at %d indices, want %d", got, test.second, wins, test.want)
		}
	}
}
