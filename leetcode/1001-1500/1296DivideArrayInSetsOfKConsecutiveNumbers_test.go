package leetcode

import (
	"testing"
)

func TestLC1296Examples(t *testing.T) {
	tests := []struct {
		nums []int
		k    int
		want bool
	}{
		{
			nums: []int{1, 2, 3, 3, 4, 4, 5, 6},
			k:    4,
			want: true,
		},
		{
			nums: []int{3, 2, 1, 2, 3, 4, 3, 4, 5, 9, 10, 11},
			k:    3,
			want: true,
		},
		{
			nums: []int{1, 2, 3, 4},
			k:    3,
			want: false,
		},
	}
	for i, test := range tests {
		got := isPossibleDivide(test.nums, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
