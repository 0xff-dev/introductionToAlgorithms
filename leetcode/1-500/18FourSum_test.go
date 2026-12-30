package leetcode

import (
	"slices"
	"testing"
)

func TestFourSum(t *testing.T) {
	got := fourSum([]int{1, 0, -1, 0, -2, 2}, 0)
	want := [][]int{{-2, -1, 1, 2}, {-2, 0, 0, 2}, {-1, 0, 0, 1}}
	for _, tuple := range got {
		slices.Sort(tuple)
	}
	slices.SortFunc(got, slices.Compare[[]int])
	if !slices.EqualFunc(got, want, slices.Equal[[]int]) {
		t.Errorf("fourSum([]int{1, 0, -1, 0, -2, 2}, 0) = %v, want %v", got, want)
	}

	got = fourSum([]int{2, 2, 2, 2, 2}, 8)
	want = [][]int{{2, 2, 2, 2}}
	for _, tuple := range got {
		slices.Sort(tuple)
	}
	slices.SortFunc(got, slices.Compare[[]int])
	if !slices.EqualFunc(got, want, slices.Equal[[]int]) {
		t.Errorf("fourSum([]int{2, 2, 2, 2, 2}, 8) = %v, want %v", got, want)
	}

}
