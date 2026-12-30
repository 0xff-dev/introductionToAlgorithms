package leetcode

import (
	"slices"
	"testing"
)

func TestLC3302Examples(t *testing.T) {
	tests := []struct {
		word1 string
		word2 string
		want  []int
	}{
		{
			word1: "vbcca",
			word2: "abc",
			want:  []int{0, 1, 2},
		},
		{
			word1: "bacdc",
			word2: "abc",
			want:  []int{1, 2, 4},
		},
		{
			word1: "aaaaaa",
			word2: "aaabc",
			want:  []int{},
		},
		{
			word1: "abc",
			word2: "ab",
			want:  []int{0, 1},
		},
	}
	for i, test := range tests {
		got := validSequence(test.word1, test.word2)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
