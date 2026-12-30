package leetcode

import (
	"testing"
)

func TestLC2179Examples(t *testing.T) {
	tests := []struct {
		nums1 []int
		nums2 []int
		want  int64
	}{
		{
			nums1: []int{2, 0, 1, 3},
			nums2: []int{0, 1, 2, 3},
			want:  1,
		},
		{
			nums1: []int{4, 0, 1, 3, 2},
			nums2: []int{4, 1, 0, 2, 3},
			want:  4,
		},
	}
	for i, test := range tests {
		got := goodTriplets(test.nums1, test.nums2)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
