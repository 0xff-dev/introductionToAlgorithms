package leetcode

import (
	"testing"
)

func TestLC2221Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, 2, 3, 4, 5},
			want: 8,
		},
		{
			nums: []int{5},
			want: 5,
		},
	}
	for i, test := range tests {
		got := triangularSum(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
