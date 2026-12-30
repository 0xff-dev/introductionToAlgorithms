package leetcode

import (
	"slices"
	"testing"
)

func TestLC3093Examples(t *testing.T) {
	tests := []struct {
		wordsContainer []string
		wordsQuery     []string
		want           []int
	}{
		{
			wordsContainer: []string{"abcd", "bcd", "xbcd"},
			wordsQuery:     []string{"cd", "bcd", "xyz"},
			want:           []int{1, 1, 1},
		},
		{
			wordsContainer: []string{"abcdefgh", "poiuygh", "ghghgh"},
			wordsQuery:     []string{"gh", "acbfgh", "acbfegh"},
			want:           []int{2, 0, 2},
		},
	}
	for i, test := range tests {
		got := stringIndices(test.wordsContainer, test.wordsQuery)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
