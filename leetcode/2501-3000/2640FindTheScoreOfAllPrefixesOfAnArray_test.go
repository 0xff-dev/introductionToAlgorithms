package leetcode

import (
	"slices"
	"testing"
)

func TestLC2640Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want []int64
	}{
		{
			nums: []int{2, 3, 7, 5, 10},
			want: []int64{4, 10, 24, 36, 56},
		},
		{
			nums: []int{1, 1, 2, 4, 8, 16},
			want: []int64{2, 4, 8, 16, 32, 64},
		},
	}
	for i, test := range tests {
		got := findPrefixScore(test.nums)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
