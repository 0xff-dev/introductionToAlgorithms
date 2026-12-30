package leetcode

import (
	"testing"
)

func TestLC1909Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want bool
	}{
		{
			nums: []int{1, 2, 10, 5, 7},
			want: true,
		},
		{
			nums: []int{2, 3, 1, 2},
			want: false,
		},
		{
			nums: []int{1, 1, 1},
			want: false,
		},
	}
	for i, test := range tests {
		got := canBeIncreasing(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
