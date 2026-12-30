package leetcode

import "testing"

func TestLC2911Examples(t *testing.T) {
	for i, test := range []struct {
		s    string
		k    int
		want int
	}{
		{
			s:    "abcac",
			k:    2,
			want: 1,
		},
		{
			s:    "abcdef",
			k:    2,
			want: 2,
		},
		{
			s:    "aabbaa",
			k:    3,
			want: 0,
		},
	} {
		got := minimumChanges(test.s, test.k)
		want := test.want
		if got != want {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
