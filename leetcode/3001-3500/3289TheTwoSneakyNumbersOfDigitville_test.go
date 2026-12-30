package leetcode

import (
	"slices"
	"testing"
)

func TestLC3289Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want []int
	}{
		{
			nums: []int{0, 1, 1, 0},
			want: []int{0, 1},
		},
		{
			nums: []int{0, 3, 2, 1, 3, 2},
			want: []int{2, 3},
		},
		{
			nums: []int{7, 1, 5, 4, 3, 4, 6, 0, 9, 5, 8, 2},
			want: []int{4, 5},
		},
	}
	for i, test := range tests {
		got := getSneakyNumbers(test.nums)
		slices.Sort(got)
		slices.Sort(test.want)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
