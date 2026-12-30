package leetcode

import (
	"slices"
	"testing"
)

func TestLC3318Examples(t *testing.T) {
	for i, test := range []struct {
		nums []int
		k    int
		x    int
		want []int
	}{
		{
			nums: []int{1, 1, 2, 2, 3, 4, 2, 3},
			k:    6,
			x:    2,
			want: []int{6, 10, 12},
		},
		{
			nums: []int{3, 8, 7, 8, 7, 5},
			k:    2,
			x:    2,
			want: []int{11, 15, 15, 15, 12},
		},
	} {
		got := findXSum(test.nums, test.k, test.x)
		want := test.want
		if !slices.Equal(got, want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
