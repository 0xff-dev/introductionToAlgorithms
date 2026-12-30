package leetcode

import (
	"testing"
)

func TestLC1567Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, -2, -3, 4},
			want: 4,
		},
		{
			nums: []int{0, 1, -2, -3, -4},
			want: 3,
		},
		{
			nums: []int{-1, -2, -3, 0, 1},
			want: 2,
		},
	}
	for i, test := range tests {
		got := getMaxLen(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
