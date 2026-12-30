package leetcode

import (
	"slices"
	"testing"
)

func TestLC3159Examples(t *testing.T) {
	tests := []struct {
		nums    []int
		queries []int
		x       int
		want    []int
	}{
		{
			nums:    []int{1, 3, 1, 7},
			queries: []int{1, 3, 2, 4},
			x:       1,
			want:    []int{0, -1, 2, -1},
		},
		{
			nums:    []int{1, 2, 3},
			queries: []int{10},
			x:       5,
			want:    []int{-1},
		},
	}
	for i, test := range tests {
		got := occurrencesOfElement(test.nums, test.queries, test.x)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
