package leetcode

import (
	"testing"
)

func TestLC2342Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{18, 43, 36, 13, 7},
			want: 54,
		},
		{
			nums: []int{10, 12, 19, 14},
			want: -1,
		},
	}
	for i, test := range tests {
		got := maximumSum2342(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
