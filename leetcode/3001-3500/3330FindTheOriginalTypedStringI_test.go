package leetcode

import (
	"testing"
)

func TestLC3330Examples(t *testing.T) {
	tests := []struct {
		word string
		want int
	}{
		{
			word: "abbcccc",
			want: 5,
		},
		{
			word: "abcd",
			want: 1,
		},
		{
			word: "aaaa",
			want: 4,
		},
	}
	for i, test := range tests {
		got := possibleStringCount(test.word)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
