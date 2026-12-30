package leetcode

import (
	"testing"
)

func TestLC3202Examples(t *testing.T) {
	tests := []struct {
		nums []int
		k    int
		want int
	}{
		{
			nums: []int{1, 2, 3, 4, 5},
			k:    2,
			want: 5,
		},
		{
			nums: []int{1, 4, 2, 3, 1, 4},
			k:    3,
			want: 4,
		},
	}
	for i, test := range tests {
		got := maximumLength3202(test.nums, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
