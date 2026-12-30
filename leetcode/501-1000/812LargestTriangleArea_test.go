package leetcode

import (
	"math"
	"testing"
)

func TestLC812Examples(t *testing.T) {
	tests := []struct {
		points [][]int
		want   float64
	}{
		{
			points: [][]int{{0, 0}, {0, 1}, {1, 0}, {0, 2}, {2, 0}},
			want:   2.0,
		},
		{
			points: [][]int{{1, 0}, {0, 0}, {0, 1}},
			want:   0.5,
		},
	}
	for i, test := range tests {
		got := largestTriangleArea(test.points)
		if math.Abs(got-test.want) > 1e-6*max(1, math.Abs(test.want)) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
