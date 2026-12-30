package leetcode

import (
	"slices"
	"testing"
)

func TestLC3324Examples(t *testing.T) {
	tests := []struct {
		target string
		want   []string
	}{
		{
			target: "abc",
			want:   []string{"a", "aa", "ab", "aba", "abb", "abc"},
		},
		{
			target: "he",
			want:   []string{"a", "b", "c", "d", "e", "f", "g", "h", "ha", "hb", "hc", "hd", "he"},
		},
	}
	for i, test := range tests {
		got := stringSequence(test.target)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
