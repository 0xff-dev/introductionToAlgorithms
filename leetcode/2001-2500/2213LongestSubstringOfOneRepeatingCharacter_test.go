package leetcode

import (
	"slices"
	"testing"
)

func TestLC2213Examples(t *testing.T) {
	tests := []struct {
		s               string
		queryCharacters string
		queryIndices    []int
		want            []int
	}{
		{
			s:               "babacc",
			queryCharacters: "bcb",
			queryIndices:    []int{1, 3, 3},
			want:            []int{3, 3, 4},
		},
		{
			s:               "abyzz",
			queryCharacters: "aa",
			queryIndices:    []int{2, 1},
			want:            []int{2, 3},
		},
	}
	for i, test := range tests {
		got := longestRepeating(test.s, test.queryCharacters, test.queryIndices)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
