package leetcode

import (
	"testing"
)

func TestLC2778Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, 2, 3, 4},
			want: 21,
		},
		{
			nums: []int{2, 7, 1, 19, 18, 3},
			want: 63,
		},
	}
	for i, test := range tests {
		got := sumOfSquares(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
