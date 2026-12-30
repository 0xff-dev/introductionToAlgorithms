package leetcode

import (
	"testing"
)

func TestLC2294Examples(t *testing.T) {
	tests := []struct {
		nums []int
		k    int
		want int
	}{
		{
			nums: []int{3, 6, 1, 2, 5},
			k:    2,
			want: 2,
		},
		{
			nums: []int{1, 2, 3},
			k:    1,
			want: 2,
		},
		{
			nums: []int{2, 2, 4, 5},
			k:    0,
			want: 3,
		},
	}
	for i, test := range tests {
		got := partitionArray(test.nums, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
