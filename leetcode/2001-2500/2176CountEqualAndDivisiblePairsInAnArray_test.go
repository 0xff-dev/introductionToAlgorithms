package leetcode

import (
	"testing"
)

func TestLC2176Examples(t *testing.T) {
	tests := []struct {
		nums []int
		k    int
		want int
	}{
		{
			nums: []int{3, 1, 2, 2, 2, 1, 3},
			k:    2,
			want: 4,
		},
		{
			nums: []int{1, 2, 3, 4},
			k:    1,
			want: 0,
		},
	}
	for i, test := range tests {
		got := countPairs2176(test.nums, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
