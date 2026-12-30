package leetcode

import (
	"testing"
)

func TestLC3876Examples(t *testing.T) {
	tests := []struct {
		nums1 []int
		want  bool
	}{
		{
			nums1: []int{1, 4, 7},
			want:  true,
		},
		{
			nums1: []int{2, 3},
			want:  false,
		},
		{
			nums1: []int{4, 6},
			want:  true,
		},
	}
	for i, test := range tests {
		got := uniformArray3876(test.nums1)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
