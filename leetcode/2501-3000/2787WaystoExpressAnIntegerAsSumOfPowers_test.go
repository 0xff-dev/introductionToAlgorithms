package leetcode

import (
	"testing"
)

func TestLC2787Examples(t *testing.T) {
	tests := []struct {
		n    int
		x    int
		want int
	}{
		{
			n:    10,
			x:    2,
			want: 1,
		},
		{
			n:    4,
			x:    1,
			want: 2,
		},
	}
	for i, test := range tests {
		got := numberOfWays2787(test.n, test.x)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
