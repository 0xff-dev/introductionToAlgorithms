package leetcode

import (
	"slices"
	"testing"
)

func TestLC1222Examples(t *testing.T) {
	for i, test := range []struct {
		queens [][]int
		king   []int
		want   [][]int
	}{
		{
			queens: [][]int{{0, 1}, {1, 0}, {4, 0}, {0, 4}, {3, 3}, {2, 4}},
			king:   []int{0, 0},
			want:   [][]int{{0, 1}, {1, 0}, {3, 3}},
		},
		{
			queens: [][]int{{0, 0}, {1, 1}, {2, 2}, {3, 4}, {3, 5}, {4, 4}, {4, 5}},
			king:   []int{3, 3},
			want:   [][]int{{2, 2}, {3, 4}, {4, 4}},
		},
	} {
		got := queensAttacktheKing(test.queens, test.king)
		want := test.want
		slices.SortFunc(got, slices.Compare[[]int])
		slices.SortFunc(want, slices.Compare[[]int])
		if !slices.EqualFunc(got, want, slices.Equal[[]int]) {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
