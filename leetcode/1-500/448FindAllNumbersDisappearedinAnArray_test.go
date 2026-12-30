package leetcode

import (
	"slices"
	"testing"
)

func TestFindDisappearedNumbers(t *testing.T) {
	got := findDisappearedNumbers([]int{4, 3, 2, 7, 8, 2, 3, 1})
	want := []int{5, 6}
	if !slices.Equal(got, want) {
		t.Errorf("findDisappearedNumbers([]int{4, 3, 2, 7, 8, 2, 3, 1}) = %v, want %v", got, want)
	}

	got = findDisappearedNumbers([]int{1, 1})
	want = []int{2}
	if !slices.Equal(got, want) {
		t.Errorf("findDisappearedNumbers([]int{1, 1}) = %v, want %v", got, want)
	}

}
