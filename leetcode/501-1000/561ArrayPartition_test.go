package leetcode

import (
	"testing"
)

func TestLC561Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, 4, 3, 2},
			want: 4,
		},
		{
			nums: []int{6, 2, 6, 5, 1, 2},
			want: 9,
		},
	}
	for i, test := range tests {
		got := arrayPairSum(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
