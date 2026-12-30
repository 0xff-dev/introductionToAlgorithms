package leetcode

import (
	"testing"
)

func TestLC1754Examples(t *testing.T) {
	tests := []struct {
		word1 string
		word2 string
		want  string
	}{
		{
			word1: "cabaa",
			word2: "bcaaa",
			want:  "cbcabaaaaa",
		},
		{
			word1: "abcabc",
			word2: "abdcaba",
			want:  "abdcabcabcaba",
		},
	}
	for i, test := range tests {
		got := largestMerge(test.word1, test.word2)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
