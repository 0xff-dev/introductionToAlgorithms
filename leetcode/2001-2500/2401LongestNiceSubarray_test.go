package leetcode

import (
	"testing"
)

func TestLC2401Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, 3, 8, 48, 10},
			want: 3,
		},
		{
			nums: []int{3, 1, 5, 11, 13},
			want: 1,
		},
	}
	for i, test := range tests {
		got := longestNiceSubarray(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
