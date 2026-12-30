package leetcode

import (
	"testing"
)

func TestLC1913Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{5, 6, 2, 7, 4},
			want: 34,
		},
		{
			nums: []int{4, 2, 5, 9, 7, 4, 8},
			want: 64,
		},
	}
	for i, test := range tests {
		got := maxProductDifference(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
