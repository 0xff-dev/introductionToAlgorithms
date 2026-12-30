package leetcode

import (
	"slices"
	"testing"
)

func TestLC2273Examples(t *testing.T) {
	tests := []struct {
		words []string
		want  []string
	}{
		{
			words: []string{"abba", "baba", "bbaa", "cd", "cd"},
			want:  []string{"abba", "cd"},
		},
		{
			words: []string{"a", "b", "c", "d", "e"},
			want:  []string{"a", "b", "c", "d", "e"},
		},
	}
	for i, test := range tests {
		got := removeAnagrams(test.words)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
