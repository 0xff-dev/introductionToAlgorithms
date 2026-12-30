package leetcode

import "testing"

func TestLC3442Examples(t *testing.T) {
	for i, test := range []struct {
		s    string
		want int
	}{
		{
			s:    "aaaaabbc",
			want: 3,
		},
		{
			s:    "abcabcab",
			want: 1,
		},
	} {
		got := maxDifference(test.s)
		want := test.want
		if got != want {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
