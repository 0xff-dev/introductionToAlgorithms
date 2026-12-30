package leetcode

import "testing"

func TestLC3714Examples(t *testing.T) {
	for i, test := range []struct {
		s    string
		want int
	}{
		{
			s:    "abbac",
			want: 4,
		},
		{
			s:    "aabcc",
			want: 3,
		},
		{
			s:    "aba",
			want: 2,
		},
	} {
		got := longestBalanced3714(test.s)
		want := test.want
		if got != want {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
