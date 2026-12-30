package leetcode

import (
	"testing"
)

func TestLC3306Examples(t *testing.T) {
	tests := []struct {
		word string
		k    int
		want int64
	}{
		{
			word: "aeioqq",
			k:    1,
			want: 0,
		},
		{
			word: "aeiou",
			k:    0,
			want: 1,
		},
	}
	for i, test := range tests {
		got := countOfSubstrings(test.word, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
