package leetcode

import (
	"testing"
)

func TestLC995Examples(t *testing.T) {
	tests := []struct {
		nums []int
		k    int
		want int
	}{
		{
			nums: []int{0, 1, 0},
			k:    1,
			want: 2,
		},
		{
			nums: []int{1, 1, 0},
			k:    2,
			want: -1,
		},
		{
			nums: []int{0, 0, 0, 1, 0, 1, 1, 0},
			k:    3,
			want: 3,
		},
	}
	for i, test := range tests {
		got := minKBitFlips(test.nums, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
