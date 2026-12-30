package leetcode

import (
	"testing"
)

func TestLC2270Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{10, 4, -8, 7},
			want: 2,
		},
		{
			nums: []int{2, 3, 1, 0},
			want: 2,
		},
	}
	for i, test := range tests {
		got := waysToSplitArray(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
