package leetcode

import (
	"testing"
)

func TestLC3163Examples(t *testing.T) {
	tests := []struct {
		word string
		want string
	}{
		{
			word: "abcde",
			want: "1a1b1c1d1e",
		},
		{
			word: "aaaaaaaaaaaaaabb",
			want: "9a5a2b",
		},
	}
	for i, test := range tests {
		got := compressedString(test.word)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
