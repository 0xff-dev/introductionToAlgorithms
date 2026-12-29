package sort

import (
	"slices"
	"testing"
)

func TestCountSort(t *testing.T) {
	for _, nums := range [][]int{nil, {0}, {10, 2, 7, 11, 23, 11, 2, 7, 0}} {
		original := slices.Clone(nums)
		want := slices.Clone(nums)
		slices.Sort(want)
		if got := CountSort(nums); !slices.Equal(got, want) || !slices.Equal(nums, original) {
			t.Fatalf("CountSort(%v) = %v, want %v with input preserved", original, got, want)
		}
	}
}
