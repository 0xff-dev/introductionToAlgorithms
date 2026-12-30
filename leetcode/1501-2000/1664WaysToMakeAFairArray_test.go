package leetcode

import (
	"testing"
)

func TestLC1664Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{2, 1, 6, 4},
			want: 1,
		},
		{
			nums: []int{1, 1, 1},
			want: 3,
		},
		{
			nums: []int{1, 2, 3},
			want: 0,
		},
	}
	for i, test := range tests {
		got := waysToMakeFair(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
