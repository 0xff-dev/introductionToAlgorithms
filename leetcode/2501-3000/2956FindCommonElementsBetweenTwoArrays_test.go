package leetcode

import (
	"slices"
	"testing"
)

func TestLC2956Examples(t *testing.T) {
	tests := []struct {
		nums1 []int
		nums2 []int
		want  []int
	}{
		{
			nums1: []int{2, 3, 2},
			nums2: []int{1, 2},
			want:  []int{2, 1},
		},
		{
			nums1: []int{4, 3, 2, 3, 1},
			nums2: []int{2, 2, 5, 2, 3, 6},
			want:  []int{3, 4},
		},
		{
			nums1: []int{3, 4, 2, 3},
			nums2: []int{1, 5},
			want:  []int{0, 0},
		},
	}
	for i, test := range tests {
		got := findIntersectionValues(test.nums1, test.nums2)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
