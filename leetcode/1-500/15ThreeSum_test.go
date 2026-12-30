package leetcode

import (
	"slices"
	"testing"
)

func TestThreeSum(t *testing.T) {
	got := threeSum([]int{-1, 0, 1, 2, -1, -4})
	want := [][]int{{-1, -1, 2}, {-1, 0, 1}}
	for _, tuple := range got {
		slices.Sort(tuple)
	}
	slices.SortFunc(got, slices.Compare[[]int])
	if !slices.EqualFunc(got, want, slices.Equal[[]int]) {
		t.Errorf("threeSum([]int{-1, 0, 1, 2, -1, -4}) = %v, want %v", got, want)
	}

	got = threeSum([]int{0, 0, 0, 0})
	want = [][]int{{0, 0, 0}}
	for _, tuple := range got {
		slices.Sort(tuple)
	}
	slices.SortFunc(got, slices.Compare[[]int])
	if !slices.EqualFunc(got, want, slices.Equal[[]int]) {
		t.Errorf("threeSum([]int{0, 0, 0, 0}) = %v, want %v", got, want)
	}

}
