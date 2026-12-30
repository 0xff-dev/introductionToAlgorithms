package leetcode

import (
	"slices"
	"testing"
)

func TestCombinationSum2(t *testing.T) {
	got := combinationSum2([]int{10, 1, 2, 7, 6, 1, 5}, 8)
	want := [][]int{{1, 1, 6}, {1, 2, 5}, {1, 7}, {2, 6}}
	for _, tuple := range got {
		slices.Sort(tuple)
	}
	slices.SortFunc(got, slices.Compare[[]int])
	if !slices.EqualFunc(got, want, slices.Equal[[]int]) {
		t.Errorf("combinationSum2([]int{10, 1, 2, 7, 6, 1, 5}, 8) = %v, want %v", got, want)
	}

	got = combinationSum2([]int{2, 5, 2, 1, 2}, 5)
	want = [][]int{{1, 2, 2}, {5}}
	for _, tuple := range got {
		slices.Sort(tuple)
	}
	slices.SortFunc(got, slices.Compare[[]int])
	if !slices.EqualFunc(got, want, slices.Equal[[]int]) {
		t.Errorf("combinationSum2([]int{2, 5, 2, 1, 2}, 5) = %v, want %v", got, want)
	}

}
