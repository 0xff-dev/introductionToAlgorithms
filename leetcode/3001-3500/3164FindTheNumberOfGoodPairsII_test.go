package leetcode

import (
	"testing"
)

func TestLC3164Examples(t *testing.T) {
	tests := []struct {
		nums1 []int
		nums2 []int
		k     int
		want  int64
	}{
		{
			nums1: []int{1, 3, 4},
			nums2: []int{1, 3, 4},
			k:     1,
			want:  5,
		},
		{
			nums1: []int{1, 2, 4, 12},
			nums2: []int{2, 4},
			k:     3,
			want:  2,
		},
	}
	for i, test := range tests {
		got := numberOfPairs3164(test.nums1, test.nums2, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
