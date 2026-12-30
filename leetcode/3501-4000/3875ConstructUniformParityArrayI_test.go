package leetcode

import (
	"testing"
)

func TestLC3875Examples(t *testing.T) {
	tests := []struct {
		nums1 []int
		want  bool
	}{
		{
			nums1: []int{2, 3},
			want:  true,
		},
		{
			nums1: []int{4, 6},
			want:  true,
		},
	}
	for i, test := range tests {
		got := uniformArray(test.nums1)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
