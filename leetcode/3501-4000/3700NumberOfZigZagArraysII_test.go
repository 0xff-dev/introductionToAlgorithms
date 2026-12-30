package leetcode

import (
	"testing"
)

func TestLC3700Examples(t *testing.T) {
	tests := []struct {
		n    int
		l    int
		r    int
		want int
	}{
		{
			n:    3,
			l:    4,
			r:    5,
			want: 2,
		},
		{
			n:    3,
			l:    1,
			r:    3,
			want: 10,
		},
	}
	for i, test := range tests {
		got := zigZagArrays3700(test.n, test.l, test.r)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
