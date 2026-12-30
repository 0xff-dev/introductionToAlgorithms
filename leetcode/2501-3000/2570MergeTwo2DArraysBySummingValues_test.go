package leetcode

import (
	"slices"
	"testing"
)

func TestLC2570Examples(t *testing.T) {
	tests := []struct {
		nums1 [][]int
		nums2 [][]int
		want  [][]int
	}{
		{
			nums1: [][]int{{1, 2}, {2, 3}, {4, 5}},
			nums2: [][]int{{1, 4}, {3, 2}, {4, 1}},
			want:  [][]int{{1, 6}, {2, 3}, {3, 2}, {4, 6}},
		},
		{
			nums1: [][]int{{2, 4}, {3, 6}, {5, 5}},
			nums2: [][]int{{1, 3}, {4, 3}},
			want:  [][]int{{1, 3}, {2, 4}, {3, 6}, {4, 3}, {5, 5}},
		},
	}
	for i, test := range tests {
		got := mergeArrays(test.nums1, test.nums2)
		if !slices.EqualFunc(got, test.want, slices.Equal[[]int]) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
