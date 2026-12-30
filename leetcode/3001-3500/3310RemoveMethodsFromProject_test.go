package leetcode

import (
	"slices"
	"testing"
)

func TestLC3310Examples(t *testing.T) {
	tests := []struct {
		n           int
		k           int
		invocations [][]int
		want        []int
	}{
		{
			n:           4,
			k:           1,
			invocations: [][]int{{1, 2}, {0, 1}, {3, 2}},
			want:        []int{0, 1, 2, 3},
		},
		{
			n:           5,
			k:           0,
			invocations: [][]int{{1, 2}, {0, 2}, {0, 1}, {3, 4}},
			want:        []int{3, 4},
		},
		{
			n:           3,
			k:           2,
			invocations: [][]int{{1, 2}, {0, 1}, {2, 0}},
			want:        []int{},
		},
	}
	for i, test := range tests {
		got := remainingMethods(test.n, test.k, test.invocations)
		slices.Sort(got)
		slices.Sort(test.want)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
