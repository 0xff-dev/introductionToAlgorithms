package leetcode

import (
	"testing"
)

func TestLC873Examples(t *testing.T) {
	tests := []struct {
		arr  []int
		want int
	}{
		{
			arr:  []int{1, 2, 3, 4, 5, 6, 7, 8},
			want: 5,
		},
		{
			arr:  []int{1, 3, 7, 11, 12, 14, 18},
			want: 3,
		},
	}
	for i, test := range tests {
		got := lenLongestFibSubseq(test.arr)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
