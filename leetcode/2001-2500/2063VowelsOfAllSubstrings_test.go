package leetcode

import (
	"testing"
)

func TestLC2063Examples(t *testing.T) {
	tests := []struct {
		word string
		want int64
	}{
		{
			word: "aba",
			want: 6,
		},
		{
			word: "abc",
			want: 3,
		},
		{
			word: "ltcd",
			want: 0,
		},
	}
	for i, test := range tests {
		got := countVowels(test.word)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
