package leetcode

import (
	"testing"
)

func TestLC3691Examples(t *testing.T) {
	tests := []struct {
		nums []int
		k    int
		want int64
	}{
		{
			nums: []int{1, 3, 2},
			k:    2,
			want: 4,
		},
		{
			nums: []int{4, 2, 5, 1},
			k:    3,
			want: 12,
		},
	}
	for i, test := range tests {
		got := maxTotalValue3691(test.nums, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
