package leetcode

import (
	"testing"
)

func TestLC3115Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{4, 2, 9, 5, 3},
			want: 3,
		},
		{
			nums: []int{4, 8, 2, 8},
			want: 0,
		},
	}
	for i, test := range tests {
		got := maximumPrimeDifference(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
