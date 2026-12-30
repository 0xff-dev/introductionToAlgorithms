package leetcode

import (
	"testing"
)

func TestLC2918Examples(t *testing.T) {
	tests := []struct {
		nums1 []int
		nums2 []int
		want  int64
	}{
		{
			nums1: []int{3, 2, 0, 1, 0},
			nums2: []int{6, 5, 0},
			want:  12,
		},
		{
			nums1: []int{2, 0, 2, 0},
			nums2: []int{1, 4},
			want:  -1,
		},
	}
	for i, test := range tests {
		got := minSum(test.nums1, test.nums2)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
