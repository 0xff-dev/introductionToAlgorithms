package leetcode

import (
	"testing"
)

func TestLC3775Examples(t *testing.T) {
	tests := []struct {
		s    string
		want string
	}{
		{
			s:    "cat and mice",
			want: "cat dna mice",
		},
		{
			s:    "book is nice",
			want: "book is ecin",
		},
		{
			s:    "banana healthy",
			want: "banana healthy",
		},
	}
	for i, test := range tests {
		got := reverseWords3775(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
