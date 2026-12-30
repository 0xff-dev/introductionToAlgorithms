package leetcode

import (
	"testing"
)

func TestLC2016Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{7, 1, 5, 4},
			want: 4,
		},
		{
			nums: []int{9, 4, 3, 2},
			want: -1,
		},
		{
			nums: []int{1, 5, 2, 10},
			want: 9,
		},
	}
	for i, test := range tests {
		got := maximumDifference(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
