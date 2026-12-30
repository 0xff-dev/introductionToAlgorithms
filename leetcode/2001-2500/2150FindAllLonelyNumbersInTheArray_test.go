package leetcode

import (
	"slices"
	"testing"
)

func TestLC2150Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want []int
	}{
		{
			nums: []int{10, 6, 5, 8},
			want: []int{10, 8},
		},
		{
			nums: []int{1, 3, 5, 3},
			want: []int{1, 5},
		},
	}
	for i, test := range tests {
		got := findLonely(test.nums)
		slices.Sort(got)
		slices.Sort(test.want)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
