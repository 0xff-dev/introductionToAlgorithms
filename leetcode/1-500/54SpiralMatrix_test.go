package leetcode

import (
	"slices"
	"testing"
)

func TestSpiralOrder(t *testing.T) {
	got := spiralOrder([][]int{{1, 2, 3}, {4, 5, 6}})
	want := []int{1, 2, 3, 6, 5, 4}
	if !slices.Equal(got, want) {
		t.Errorf("spiralOrder([][]int{{1, 2, 3}, {4, 5, 6}}) = %v, want %v", got, want)
	}

	got = spiralOrder([][]int{{1}, {2}, {3}})
	want = []int{1, 2, 3}
	if !slices.Equal(got, want) {
		t.Errorf("spiralOrder([][]int{{1}, {2}, {3}}) = %v, want %v", got, want)
	}

}
