package leetcode

import "testing"

func TestLC3443Examples(t *testing.T) {
	for i, test := range []struct {
		s    string
		k    int
		want int
	}{
		{
			s:    "NWSE",
			k:    1,
			want: 3,
		},
		{
			s:    "NSWWEW",
			k:    3,
			want: 6,
		},
	} {
		got := maxDistance3443(test.s, test.k)
		want := test.want
		if got != want {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
