package leetcode

import (
	"testing"
)

func TestLC594Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, 3, 2, 2, 5, 2, 3, 7},
			want: 5,
		},
		{
			nums: []int{1, 2, 3, 4},
			want: 2,
		},
		{
			nums: []int{1, 1, 1, 1},
			want: 0,
		},
	}
	for i, test := range tests {
		got := findLHS(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
