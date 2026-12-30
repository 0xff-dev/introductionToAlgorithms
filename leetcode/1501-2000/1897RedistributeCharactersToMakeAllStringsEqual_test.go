package leetcode

import (
	"testing"
)

func TestLC1897Examples(t *testing.T) {
	tests := []struct {
		words []string
		want  bool
	}{
		{
			words: []string{"abc", "aabc", "bc"},
			want:  true,
		},
		{
			words: []string{"ab", "a"},
			want:  false,
		},
	}
	for i, test := range tests {
		got := makeEqual(test.words)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
