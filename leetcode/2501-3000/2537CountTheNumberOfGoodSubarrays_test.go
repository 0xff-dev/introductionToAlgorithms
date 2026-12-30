package leetcode

import (
	"testing"
)

func TestLC2537Examples(t *testing.T) {
	tests := []struct {
		nums []int
		k    int
		want int64
	}{
		{
			nums: []int{1, 1, 1, 1, 1},
			k:    10,
			want: 1,
		},
		{
			nums: []int{3, 1, 4, 3, 2, 2, 4},
			k:    2,
			want: 4,
		},
	}
	for i, test := range tests {
		got := countGood(test.nums, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
