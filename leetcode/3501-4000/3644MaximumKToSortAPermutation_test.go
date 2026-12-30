package leetcode

import (
	"testing"
)

func TestLC3644Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{0, 3, 2, 1},
			want: 1,
		},
		{
			nums: []int{0, 1, 3, 2},
			want: 2,
		},
		{
			nums: []int{3, 2, 1, 0},
			want: 0,
		},
	}
	for i, test := range tests {
		got := sortPermutation(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
