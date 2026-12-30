package leetcode

import (
	"testing"
)

func TestLC2040Examples(t *testing.T) {
	tests := []struct {
		nums1 []int
		nums2 []int
		k     int64
		want  int64
	}{
		{
			nums1: []int{2, 5},
			nums2: []int{3, 4},
			k:     2,
			want:  8,
		},
		{
			nums1: []int{-4, -2, 0, 3},
			nums2: []int{2, 4},
			k:     6,
			want:  0,
		},
		{
			nums1: []int{-2, -1, 0, 1, 2},
			nums2: []int{-3, -1, 2, 4, 5},
			k:     3,
			want:  -6,
		},
	}
	for i, test := range tests {
		got := kthSmallestProduct(test.nums1, test.nums2, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
