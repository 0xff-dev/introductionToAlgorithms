package leetcode

import (
	"testing"
)

func TestLC1961Examples(t *testing.T) {
	tests := []struct {
		s     string
		words []string
		want  bool
	}{
		{
			s:     "iloveleetcode",
			words: []string{"i", "love", "leetcode", "apples"},
			want:  true,
		},
		{
			s:     "iloveleetcode",
			words: []string{"apples", "i", "love", "leetcode"},
			want:  false,
		},
	}
	for i, test := range tests {
		got := isPrefixString(test.s, test.words)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
