package leetcode

import (
	"slices"
	"testing"
)

func TestLC1078Examples(t *testing.T) {
	tests := []struct {
		text   string
		first  string
		second string
		want   []string
	}{
		{
			text:   "alice is a good girl she is a good student",
			first:  "a",
			second: "good",
			want:   []string{"girl", "student"},
		},
		{
			text:   "we will we will rock you",
			first:  "we",
			second: "will",
			want:   []string{"we", "rock"},
		},
	}
	for i, test := range tests {
		got := findOcurrences(test.text, test.first, test.second)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
