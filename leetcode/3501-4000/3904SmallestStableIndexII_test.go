package leetcode

import (
	"testing"
)

func TestLC3904Examples(t *testing.T) {
	tests := []struct {
		nums []int
		k    int
		want int
	}{
		{
			nums: []int{5, 0, 1, 4},
			k:    3,
			want: 3,
		},
		{
			nums: []int{3, 2, 1},
			k:    1,
			want: -1,
		},
		{
			nums: []int{0},
			k:    0,
			want: 0,
		},
	}
	for i, test := range tests {
		got := firstStableIndex3904(test.nums, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
