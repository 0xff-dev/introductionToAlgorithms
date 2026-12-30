package leetcode

import (
	"testing"
)

func TestLC3121Examples(t *testing.T) {
	tests := []struct {
		word string
		want int
	}{
		{
			word: "aaAbcBC",
			want: 3,
		},
		{
			word: "abc",
			want: 0,
		},
		{
			word: "AbBCab",
			want: 0,
		},
	}
	for i, test := range tests {
		got := numberOfSpecialChars3121(test.word)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
