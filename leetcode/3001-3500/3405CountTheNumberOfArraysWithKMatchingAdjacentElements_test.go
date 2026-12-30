package leetcode

import "testing"

func TestLC3405Examples(t *testing.T) {
	for i, test := range []struct {
		n    int
		m    int
		k    int
		want int
	}{
		{
			n:    3,
			m:    2,
			k:    1,
			want: 4,
		},
		{
			n:    4,
			m:    2,
			k:    2,
			want: 6,
		},
		{
			n:    5,
			m:    2,
			k:    0,
			want: 2,
		},
	} {
		got := countGoodArrays(test.n, test.m, test.k)
		want := test.want
		if got != want {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
