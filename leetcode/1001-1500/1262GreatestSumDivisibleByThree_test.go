package leetcode

import (
	"testing"
)

func TestLC1262Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{3, 6, 5, 1, 8},
			want: 18,
		},
		{
			nums: []int{4},
			want: 0,
		},
		{
			nums: []int{1, 2, 3, 4, 4},
			want: 12,
		},
	}
	for i, test := range tests {
		got := maxSumDivThree(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
