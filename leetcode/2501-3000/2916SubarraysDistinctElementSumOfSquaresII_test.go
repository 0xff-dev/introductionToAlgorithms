package leetcode

import (
	"testing"
)

func TestLC2916Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, 2, 1},
			want: 15,
		},
		{
			nums: []int{2, 2},
			want: 3,
		},
	}
	for i, test := range tests {
		got := sumCounts2916(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
