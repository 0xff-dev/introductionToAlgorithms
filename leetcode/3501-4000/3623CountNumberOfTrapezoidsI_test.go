package leetcode

import (
	"testing"
)

func TestLC3623Examples(t *testing.T) {
	tests := []struct {
		points [][]int
		want   int
	}{
		{
			points: [][]int{{1, 0}, {2, 0}, {3, 0}, {2, 2}, {3, 2}},
			want:   3,
		},
		{
			points: [][]int{{0, 0}, {1, 0}, {0, 1}, {2, 1}},
			want:   1,
		},
	}
	for i, test := range tests {
		got := countTrapezoids(test.points)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
