package leetcode

import (
	"testing"
)

func TestLC3333Examples(t *testing.T) {
	tests := []struct {
		word string
		k    int
		want int
	}{
		{
			word: "aabbccdd",
			k:    7,
			want: 5,
		},
		{
			word: "aabbccdd",
			k:    8,
			want: 1,
		},
		{
			word: "aaabbb",
			k:    3,
			want: 8,
		},
	}
	for i, test := range tests {
		got := possibleStringCount3333(test.word, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
