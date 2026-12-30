package leetcode

import (
	"testing"
)

func TestLC628Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, 2, -3},
			want: -6,
		},
		{
			nums: []int{1, 2, 3, 4},
			want: 24,
		},
		{
			nums: []int{-1, -2, -3},
			want: -6,
		},
	}
	for i, test := range tests {
		got := maximumProduct(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
