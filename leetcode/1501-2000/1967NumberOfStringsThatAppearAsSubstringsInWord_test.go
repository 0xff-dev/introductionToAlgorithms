package leetcode

import (
	"testing"
)

func TestLC1967Examples(t *testing.T) {
	tests := []struct {
		patterns []string
		word     string
		want     int
	}{
		{
			patterns: []string{"a", "abc", "bc", "d"},
			word:     "abc",
			want:     3,
		},
		{
			patterns: []string{"a", "b", "c"},
			word:     "aaaaabbbbb",
			want:     2,
		},
		{
			patterns: []string{"a", "a", "a"},
			word:     "ab",
			want:     3,
		},
	}
	for i, test := range tests {
		got := numOfStrings(test.patterns, test.word)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
