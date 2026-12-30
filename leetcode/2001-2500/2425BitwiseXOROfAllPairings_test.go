package leetcode

import (
	"testing"
)

func TestLC2425Examples(t *testing.T) {
	tests := []struct {
		nums1 []int
		nums2 []int
		want  int
	}{
		{
			nums1: []int{2, 1, 3},
			nums2: []int{10, 2, 5, 0},
			want:  13,
		},
		{
			nums1: []int{1, 2},
			nums2: []int{3, 4},
			want:  0,
		},
	}
	for i, test := range tests {
		got := xorAllNums(test.nums1, test.nums2)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
