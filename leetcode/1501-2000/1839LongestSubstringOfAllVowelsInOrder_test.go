package leetcode

import (
	"testing"
)

func TestLC1839Examples(t *testing.T) {
	tests := []struct {
		word string
		want int
	}{
		{
			word: "aeiaaioaaaaeiiiiouuuooaauuaeiu",
			want: 13,
		},
		{
			word: "aeeeiiiioooauuuaeiou",
			want: 5,
		},
		{
			word: "a",
			want: 0,
		},
	}
	for i, test := range tests {
		got := longestBeautifulSubstring(test.word)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
