package leetcode

import (
	"slices"
	"testing"
)

func TestLC1520Examples(t *testing.T) {
	for i, test := range []struct {
		s    string
		want []string
	}{
		{
			s:    "adefaddaccc",
			want: []string{"e", "f", "ccc"},
		},
		{
			s:    "abbaccd",
			want: []string{"d", "bb", "cc"},
		},
	} {
		got := maxNumOfSubstrings(test.s)
		want := test.want
		slices.Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
