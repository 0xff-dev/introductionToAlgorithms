package sort

import (
	"slices"
	"testing"
)

func TestMergeSort(t *testing.T) {
	for _, input := range [][]int{
		nil,
		{4},
		{1, 2, 3, 4, 5},
		{6, 3, 7, 9, 1, 0, 23},
		{5, 5, -1, 0, 5, -1},
	} {
		got, want := slices.Clone(input), slices.Clone(input)
		MergeSort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("MergeSort(%v) = %v, want %v", input, got, want)
		}
	}
}

func TestMergeSortSubslice(t *testing.T) {
	nums := []int{10, 3, 2, 1, 20}
	MergeSort(nums[1:4])
	if want := []int{10, 1, 2, 3, 20}; !slices.Equal(nums, want) {
		t.Errorf("sorting a subslice produced %v, want %v", nums, want)
	}
}
