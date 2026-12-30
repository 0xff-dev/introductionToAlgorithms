package leetcode

import (
	"testing"
)

func TestLC1753Examples(t *testing.T) {
	tests := []struct {
		a    int
		b    int
		c    int
		want int
	}{
		{
			a:    2,
			b:    4,
			c:    6,
			want: 6,
		},
		{
			a:    4,
			b:    4,
			c:    6,
			want: 7,
		},
		{
			a:    1,
			b:    8,
			c:    8,
			want: 8,
		},
	}
	for i, test := range tests {
		got := maximumScore1753(test.a, test.b, test.c)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
