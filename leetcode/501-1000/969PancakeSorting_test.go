package leetcode

import (
	"slices"
	"testing"
)

func TestPancakeSort(t *testing.T) {
	for _, nums := range [][]int{{1}, {1, 2, 3}, {3, 2, 4, 1}, {6, 5, 4, 3, 2, 1}} {
		original := slices.Clone(nums)
		flips := pancakeSort(slices.Clone(original))
		if len(flips) > 10*len(original) {
			t.Fatalf("too many flips: %v", flips)
		}
		for _, k := range flips {
			if k < 1 || k > len(original) {
				t.Fatalf("invalid flip length %d for %v", k, nums)
			}
			slices.Reverse(original[:k])
		}
		if !slices.IsSorted(original) {
			t.Fatalf("after applying flips %v to %v, got %v", flips, nums, original)
		}
	}
}
