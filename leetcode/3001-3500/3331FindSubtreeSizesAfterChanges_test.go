package leetcode

import (
	"slices"
	"testing"
)

func TestLC3331Examples(t *testing.T) {
	tests := []struct {
		parent []int
		s      string
		want   []int
	}{
		{
			parent: []int{-1, 0, 0, 1, 1, 1},
			s:      "abaabc",
			want:   []int{6, 3, 1, 1, 1, 1},
		},
		{
			parent: []int{-1, 0, 4, 0, 1},
			s:      "abbba",
			want:   []int{5, 2, 1, 1, 1},
		},
	}
	for i, test := range tests {
		got := findSubtreeSizes(test.parent, test.s)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
