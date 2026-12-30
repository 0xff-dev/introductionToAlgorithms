package leetcode

import (
	"testing"
)

func TestLC1935Examples(t *testing.T) {
	tests := []struct {
		text          string
		brokenLetters string
		want          int
	}{
		{
			text:          "hello world",
			brokenLetters: "ad",
			want:          1,
		},
		{
			text:          "leet code",
			brokenLetters: "lt",
			want:          1,
		},
		{
			text:          "leet code",
			brokenLetters: "e",
			want:          0,
		},
	}
	for i, test := range tests {
		got := canBeTypedWords(test.text, test.brokenLetters)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
