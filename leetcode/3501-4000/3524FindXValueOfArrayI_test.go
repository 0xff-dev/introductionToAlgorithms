package leetcode

import (
	"slices"
	"testing"
)

func TestLC3524Examples(t *testing.T) {
	tests := []struct {
		nums []int
		k    int
		want []int64
	}{
		{
			nums: []int{1, 2, 3, 4, 5},
			k:    3,
			want: []int64{9, 2, 4},
		},
		{
			nums: []int{1, 2, 4, 8, 16, 32},
			k:    4,
			want: []int64{18, 1, 2, 0},
		},
		{
			nums: []int{1, 1, 2, 1, 1},
			k:    2,
			want: []int64{9, 6},
		},
	}
	for i, test := range tests {
		got := resultArray3524(test.nums, test.k)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
