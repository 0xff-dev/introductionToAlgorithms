package leetcode

import "testing"

func TestLC1201Examples(t *testing.T) {
	for i, test := range []struct {
		n    int
		a    int
		b    int
		c    int
		want int
	}{
		{
			n:    3,
			a:    2,
			b:    3,
			c:    5,
			want: 4,
		},
		{
			n:    4,
			a:    2,
			b:    3,
			c:    4,
			want: 6,
		},
		{
			n:    5,
			a:    2,
			b:    11,
			c:    13,
			want: 10,
		},
	} {
		got := nthUglyNumber1201(test.n, test.a, test.b, test.c)
		want := test.want
		if got != want {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
