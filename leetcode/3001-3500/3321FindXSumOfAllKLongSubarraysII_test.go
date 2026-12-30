package leetcode

import (
	"slices"
	"testing"
)

func TestLC3321Examples(t *testing.T) {
	tests := []struct {
		nums []int
		k    int
		x    int
		want []int64
	}{
		{
			nums: []int{1, 1, 2, 2, 3, 4, 2, 3},
			k:    6,
			x:    2,
			want: []int64{6, 10, 12},
		},
		{
			nums: []int{3, 8, 7, 8, 7, 5},
			k:    2,
			x:    2,
			want: []int64{11, 15, 15, 15, 12},
		},
	}
	for i, test := range tests {
		got := findXSum3321(test.nums, test.k, test.x)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
