package leetcode

import "testing"

func TestLC2839Examples(t *testing.T) {
	for i, test := range []struct {
		s1   string
		s2   string
		want bool
	}{
		{
			s1:   "abcd",
			s2:   "cdab",
			want: true,
		},
		{
			s1:   "abcd",
			s2:   "dacb",
			want: false,
		},
	} {
		got := canBeEqual2839(test.s1, test.s2)
		want := test.want
		if got != want {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
