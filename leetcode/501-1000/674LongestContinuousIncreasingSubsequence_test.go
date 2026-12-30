package leetcode

import (
	"testing"
)

func TestLC674Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, 3, 5, 4, 7},
			want: 3,
		},
		{
			nums: []int{2, 2, 2, 2, 2},
			want: 1,
		},
	}
	for i, test := range tests {
		got := findLengthOfLCIS(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
