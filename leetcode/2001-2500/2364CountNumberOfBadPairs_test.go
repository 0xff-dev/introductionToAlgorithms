package leetcode

import (
	"testing"
)

func TestLC2364Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int64
	}{
		{
			nums: []int{4, 1, 3, 3},
			want: 5,
		},
		{
			nums: []int{1, 2, 3, 4, 5},
			want: 0,
		},
	}
	for i, test := range tests {
		got := countBadPairs(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
