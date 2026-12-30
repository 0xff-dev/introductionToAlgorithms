package leetcode

import (
	"testing"
)

func TestLC1209Examples(t *testing.T) {
	tests := []struct {
		s    string
		k    int
		want string
	}{
		{
			s:    "abcd",
			k:    2,
			want: "abcd",
		},
		{
			s:    "deeedbbcccbdaa",
			k:    3,
			want: "aa",
		},
		{
			s:    "pbbcggttciiippooaais",
			k:    2,
			want: "ps",
		},
	}
	for i, test := range tests {
		got := removeDuplicates1209(test.s, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
