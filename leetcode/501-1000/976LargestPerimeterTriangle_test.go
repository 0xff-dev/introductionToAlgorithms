package leetcode

import (
	"testing"
)

func TestLC976Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{2, 1, 2},
			want: 5,
		},
		{
			nums: []int{1, 2, 1, 10},
			want: 0,
		},
	}
	for i, test := range tests {
		got := largestPerimeter976(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
