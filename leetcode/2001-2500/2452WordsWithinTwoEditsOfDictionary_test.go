package leetcode

import (
	"slices"
	"testing"
)

func TestLC2452Examples(t *testing.T) {
	tests := []struct {
		queries    []string
		dictionary []string
		want       []string
	}{
		{
			queries:    []string{"word", "note", "ants", "wood"},
			dictionary: []string{"wood", "joke", "moat"},
			want:       []string{"word", "note", "wood"},
		},
		{
			queries:    []string{"yes"},
			dictionary: []string{"not"},
			want:       []string{},
		},
	}
	for i, test := range tests {
		got := twoEditWords(test.queries, test.dictionary)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
