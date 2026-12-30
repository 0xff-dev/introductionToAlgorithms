package leetcode

import (
	"slices"
	"testing"
)

func TestLC3731Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want []int
	}{
		{
			nums: []int{1, 4, 2, 5},
			want: []int{3},
		},
		{
			nums: []int{7, 8, 6, 9},
			want: []int{},
		},
		{
			nums: []int{5, 1},
			want: []int{2, 3, 4},
		},
	}
	for i, test := range tests {
		got := findMissingElements(test.nums)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
