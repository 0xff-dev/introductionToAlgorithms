package leetcode

import (
	"slices"
	"testing"
)

func TestLC966Examples(t *testing.T) {
	tests := []struct {
		wordlist []string
		queries  []string
		want     []string
	}{
		{
			wordlist: []string{"KiTe", "kite", "hare", "Hare"},
			queries:  []string{"kite", "Kite", "KiTe", "Hare", "HARE", "Hear", "hear", "keti", "keet", "keto"},
			want:     []string{"kite", "KiTe", "KiTe", "Hare", "hare", "", "", "KiTe", "", "KiTe"},
		},
		{
			wordlist: []string{"yellow"},
			queries:  []string{"YellOw"},
			want:     []string{"yellow"},
		},
	}
	for i, test := range tests {
		got := spellchecker(test.wordlist, test.queries)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
