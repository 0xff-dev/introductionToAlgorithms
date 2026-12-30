package leetcode

import (
	"testing"
)

func TestLC1855Examples(t *testing.T) {
	tests := []struct {
		nums1 []int
		nums2 []int
		want  int
	}{
		{
			nums1: []int{55, 30, 5, 4, 2},
			nums2: []int{100, 20, 10, 10, 5},
			want:  2,
		},
		{
			nums1: []int{2, 2, 2},
			nums2: []int{10, 10, 1},
			want:  1,
		},
		{
			nums1: []int{30, 29, 19, 5},
			nums2: []int{25, 25, 25, 25, 25},
			want:  2,
		},
	}
	for i, test := range tests {
		got := maxDistance1855(test.nums1, test.nums2)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
