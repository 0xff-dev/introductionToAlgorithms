package leetcode

import (
	"slices"
	"testing"
)

func TestLC1912Examples(t *testing.T) {
	state := Constructor1912(3, [][]int{{0, 1, 5}, {0, 2, 6}, {0, 3, 7}, {1, 1, 4}, {1, 2, 7}, {2, 1, 5}})
	{
		got := state.Search(1)
		var want []int = []int{1, 0, 2}
		if !slices.Equal(got, want) {
			t.Fatalf("step 2 (search): got %v, want %v", got, want)
		}
	}
	state.Rent(0, 1)
	state.Rent(1, 2)
	{
		got := state.Report()
		var want [][]int = [][]int{{0, 1}, {1, 2}}
		if !slices.EqualFunc(got, want, slices.Equal[[]int]) {
			t.Fatalf("step 5 (report): got %v, want %v", got, want)
		}
	}
	state.Drop(1, 2)
	{
		got := state.Search(2)
		var want []int = []int{0, 1}
		if !slices.Equal(got, want) {
			t.Fatalf("step 7 (search): got %v, want %v", got, want)
		}
	}
}
