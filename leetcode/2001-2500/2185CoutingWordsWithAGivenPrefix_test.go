package leetcode

import (
	"testing"
)

func TestLC2185Examples(t *testing.T) {
	tests := []struct {
		words []string
		pref  string
		want  int
	}{
		{
			words: []string{"pay", "attention", "practice", "attend"},
			pref:  "at",
			want:  2,
		},
		{
			words: []string{"leetcode", "win", "loops", "success"},
			pref:  "code",
			want:  0,
		},
	}
	for i, test := range tests {
		got := prefixCount(test.words, test.pref)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
