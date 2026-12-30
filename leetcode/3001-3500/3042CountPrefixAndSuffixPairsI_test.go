package leetcode

import (
	"testing"
)

func TestLC3042Examples(t *testing.T) {
	tests := []struct {
		words []string
		want  int
	}{
		{
			words: []string{"a", "aba", "ababa", "aa"},
			want:  4,
		},
		{
			words: []string{"pa", "papa", "ma", "mama"},
			want:  2,
		},
		{
			words: []string{"abab", "ab"},
			want:  0,
		},
	}
	for i, test := range tests {
		got := countPrefixSuffixPairs(test.words)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
