package sort

import (
	"slices"
	"testing"
)

func TestCountingSort(t *testing.T) {
	for _, nums := range [][]int{nil, {0}, {10, 2, 7, 11, 23, 11, 2, 7, 0}} {
		original := slices.Clone(nums)
		want := slices.Clone(nums)
		slices.Sort(want)
		if got := CountingSort(nums); !slices.Equal(got, want) || !slices.Equal(nums, original) {
			t.Fatalf("CountingSort(%v) = %v, want %v with input preserved", original, got, want)
		}
	}
}
