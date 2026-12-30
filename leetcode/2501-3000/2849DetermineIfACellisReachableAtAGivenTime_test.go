package leetcode

import (
	"testing"
)

func TestLC2849Examples(t *testing.T) {
	tests := []struct {
		sx   int
		sy   int
		fx   int
		fy   int
		t    int
		want bool
	}{
		{
			sx:   2,
			sy:   4,
			fx:   7,
			fy:   7,
			t:    6,
			want: true,
		},
		{
			sx:   3,
			sy:   1,
			fx:   7,
			fy:   3,
			t:    3,
			want: false,
		},
	}
	for i, test := range tests {
		got := isReachableAtTime(test.sx, test.sy, test.fx, test.fy, test.t)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
