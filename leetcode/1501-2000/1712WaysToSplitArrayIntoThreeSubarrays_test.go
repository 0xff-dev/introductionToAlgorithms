package leetcode

import (
	"testing"
)

func TestLC1712Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, 1, 1},
			want: 1,
		},
		{
			nums: []int{1, 2, 2, 2, 5, 0},
			want: 3,
		},
		{
			nums: []int{3, 2, 1},
			want: 0,
		},
	}
	for i, test := range tests {
		got := waysToSplit(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
