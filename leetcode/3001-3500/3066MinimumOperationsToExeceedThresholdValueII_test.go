package leetcode

import (
	"testing"
)

func TestLC3066Examples(t *testing.T) {
	tests := []struct {
		nums []int
		k    int
		want int
	}{
		{
			nums: []int{2, 11, 10, 1, 3},
			k:    10,
			want: 2,
		},
		{
			nums: []int{1, 1, 2, 4, 9},
			k:    20,
			want: 4,
		},
	}
	for i, test := range tests {
		got := minOperations3066(test.nums, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
