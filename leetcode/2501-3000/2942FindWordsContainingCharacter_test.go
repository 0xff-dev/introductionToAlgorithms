package leetcode

import (
	"slices"
	"testing"
)

func TestLC2942Examples(t *testing.T) {
	for i, test := range []struct {
		words []string
		x     byte
		want  []int
	}{
		{
			words: []string{"leet", "code"},
			x:     'e',
			want:  []int{0, 1},
		},
		{
			words: []string{"abc", "bcd", "aaaa", "cbc"},
			x:     'a',
			want:  []int{0, 2},
		},
		{
			words: []string{"abc", "bcd", "aaaa", "cbc"},
			x:     'z',
			want:  []int{},
		},
	} {
		got := findWordsContaining(test.words, test.x)
		want := test.want
		if !slices.Equal(got, want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
