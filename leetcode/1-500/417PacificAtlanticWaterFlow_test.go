package leetcode

import (
	"slices"
	"testing"
)

func TestPacificAtlantic(t *testing.T) {
	got := pacificAtlantic([][]int{{1, 2, 2, 3, 5}, {3, 2, 3, 4, 4}, {2, 4, 5, 3, 1}, {6, 7, 1, 4, 5}, {5, 1, 1, 2, 4}})
	want := [][]int{{0, 4}, {1, 3}, {1, 4}, {2, 2}, {3, 0}, {3, 1}, {4, 0}}
	slices.SortFunc(got, slices.Compare[[]int])
	if !slices.EqualFunc(got, want, slices.Equal[[]int]) {
		t.Errorf("pacificAtlantic([][]int{{1, 2, 2, 3, 5}, {3, 2, 3, 4, 4}, {2, 4, 5, 3, 1}, {6, 7, 1, 4, 5}, {5, 1, 1, 2, 4}}) = %v, want %v", got, want)
	}

	got = pacificAtlantic([][]int{{1}})
	want = [][]int{{0, 0}}
	slices.SortFunc(got, slices.Compare[[]int])
	if !slices.EqualFunc(got, want, slices.Equal[[]int]) {
		t.Errorf("pacificAtlantic([][]int{{1}}) = %v, want %v", got, want)
	}

}
