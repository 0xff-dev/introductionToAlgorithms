package leetcode

import (
	"slices"
	"testing"
)

func TestIntersect350(t *testing.T) {
	got := intersect350([]int{1, 2, 2, 1}, []int{2, 2})
	want := []int{2, 2}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("intersect350([]int{1, 2, 2, 1}, []int{2, 2}) = %v, want %v", got, want)
	}

	got = intersect350([]int{4, 9, 5}, []int{9, 4, 9, 8, 4})
	want = []int{4, 9}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("intersect350([]int{4, 9, 5}, []int{9, 4, 9, 8, 4}) = %v, want %v", got, want)
	}

}
