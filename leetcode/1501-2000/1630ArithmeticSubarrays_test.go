package leetcode

import (
	"slices"
	"testing"
)

func TestLC1630Examples(t *testing.T) {
	tests := []struct {
		nums []int
		l    []int
		r    []int
		want []bool
	}{
		{
			nums: []int{4, 6, 5, 9, 3, 7},
			l:    []int{0, 0, 2},
			r:    []int{2, 3, 5},
			want: []bool{true, false, true},
		},
		{
			nums: []int{-12, -9, -3, -12, -6, 15, 20, -25, -20, -15, -10},
			l:    []int{0, 1, 6, 4, 8, 7},
			r:    []int{4, 4, 9, 7, 9, 10},
			want: []bool{false, true, false, false, true, true},
		},
	}
	for i, test := range tests {
		got := checkArithmeticSubarrays(test.nums, test.l, test.r)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
