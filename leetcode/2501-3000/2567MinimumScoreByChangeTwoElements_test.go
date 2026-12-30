package leetcode

import (
	"testing"
)

func TestLC2567Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, 4, 7, 8, 5},
			want: 3,
		},
		{
			nums: []int{1, 4, 3},
			want: 0,
		},
	}
	for i, test := range tests {
		got := minimizeSum(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
