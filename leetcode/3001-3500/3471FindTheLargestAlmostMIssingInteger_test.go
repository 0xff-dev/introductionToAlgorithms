package leetcode

import (
	"testing"
)

func TestLC3471Examples(t *testing.T) {
	tests := []struct {
		nums []int
		k    int
		want int
	}{
		{
			nums: []int{3, 9, 2, 1, 7},
			k:    3,
			want: 7,
		},
		{
			nums: []int{3, 9, 7, 2, 1, 7},
			k:    4,
			want: 3,
		},
		{
			nums: []int{0, 0},
			k:    1,
			want: -1,
		},
	}
	for i, test := range tests {
		got := largestInteger3471(test.nums, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
