package leetcode

import (
	"slices"
	"testing"
)

func TestLC2559Examples(t *testing.T) {
	tests := []struct {
		words   []string
		queries [][]int
		want    []int
	}{
		{
			words:   []string{"aba", "bcb", "ece", "aa", "e"},
			queries: [][]int{{0, 2}, {1, 4}, {1, 1}},
			want:    []int{2, 3, 0},
		},
		{
			words:   []string{"a", "e", "i"},
			queries: [][]int{{0, 2}, {0, 1}, {2, 2}},
			want:    []int{3, 2, 1},
		},
	}
	for i, test := range tests {
		got := vowelStrings(test.words, test.queries)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
