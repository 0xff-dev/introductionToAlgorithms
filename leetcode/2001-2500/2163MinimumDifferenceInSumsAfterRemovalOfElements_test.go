package leetcode

import (
	"testing"
)

func TestLC2163Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int64
	}{
		{
			nums: []int{3, 1, 2},
			want: -1,
		},
		{
			nums: []int{7, 9, 5, 8, 1, 3},
			want: 1,
		},
	}
	for i, test := range tests {
		got := minimumDifference(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
