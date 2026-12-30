package leetcode

import (
	"testing"
)

func TestLC3375Examples(t *testing.T) {
	tests := []struct {
		nums []int
		k    int
		want int
	}{
		{
			nums: []int{5, 2, 5, 4, 5},
			k:    2,
			want: 2,
		},
		{
			nums: []int{2, 1, 2},
			k:    2,
			want: -1,
		},
		{
			nums: []int{9, 7, 5, 3},
			k:    1,
			want: 4,
		},
	}
	for i, test := range tests {
		got := minOperations3375(test.nums, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
