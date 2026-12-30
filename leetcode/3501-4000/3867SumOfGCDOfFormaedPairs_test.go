package leetcode

import (
	"testing"
)

func TestLC3867Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int64
	}{
		{
			nums: []int{2, 6, 4},
			want: 2,
		},
		{
			nums: []int{3, 6, 2, 8},
			want: 5,
		},
	}
	for i, test := range tests {
		got := gcdSum(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
