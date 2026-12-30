package leetcode

import (
	"testing"
)

func TestLC2897Examples(t *testing.T) {
	tests := []struct {
		nums []int
		k    int
		want int
	}{
		{
			nums: []int{2, 6, 5, 8},
			k:    2,
			want: 261,
		},
		{
			nums: []int{4, 5, 4, 7},
			k:    3,
			want: 90,
		},
	}
	for i, test := range tests {
		got := maxSum2897(test.nums, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
