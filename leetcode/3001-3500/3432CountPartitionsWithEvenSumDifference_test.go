package leetcode

import (
	"testing"
)

func TestLC3432Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{10, 10, 3, 7, 6},
			want: 4,
		},
		{
			nums: []int{1, 2, 2},
			want: 0,
		},
		{
			nums: []int{2, 4, 6, 8},
			want: 3,
		},
	}
	for i, test := range tests {
		got := countPartitions(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
