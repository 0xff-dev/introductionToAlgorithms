package leetcode

import (
	"testing"
)

func TestLC1775Examples(t *testing.T) {
	tests := []struct {
		nums1 []int
		nums2 []int
		want  int
	}{
		{
			nums1: []int{1, 2, 3, 4, 5, 6},
			nums2: []int{1, 1, 2, 2, 2, 2},
			want:  3,
		},
		{
			nums1: []int{1, 1, 1, 1, 1, 1, 1},
			nums2: []int{6},
			want:  -1,
		},
		{
			nums1: []int{6, 6},
			nums2: []int{1},
			want:  3,
		},
	}
	for i, test := range tests {
		got := minOperations1775(test.nums1, test.nums2)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
