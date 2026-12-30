package leetcode

import (
	"testing"
)

func TestLC1401Examples(t *testing.T) {
	tests := []struct {
		radius  int
		xCenter int
		yCenter int
		x1      int
		y1      int
		x2      int
		y2      int
		want    bool
	}{
		{
			radius:  1,
			xCenter: 0,
			yCenter: 0,
			x1:      1,
			y1:      -1,
			x2:      3,
			y2:      1,
			want:    true,
		},
		{
			radius:  1,
			xCenter: 1,
			yCenter: 1,
			x1:      1,
			y1:      -3,
			x2:      2,
			y2:      -1,
			want:    false,
		},
		{
			radius:  1,
			xCenter: 0,
			yCenter: 0,
			x1:      -1,
			y1:      0,
			x2:      0,
			y2:      1,
			want:    true,
		},
	}
	for i, test := range tests {
		got := checkOverlap(test.radius, test.xCenter, test.yCenter, test.x1, test.y1, test.x2, test.y2)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
