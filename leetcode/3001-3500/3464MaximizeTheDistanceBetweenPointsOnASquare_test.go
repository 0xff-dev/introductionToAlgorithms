package leetcode

import (
	"testing"
)

func TestLC3464Examples(t *testing.T) {
	tests := []struct {
		side   int
		points [][]int
		k      int
		want   int
	}{
		{
			side:   2,
			points: [][]int{{0, 2}, {2, 0}, {2, 2}, {0, 0}},
			k:      4,
			want:   2,
		},
		{
			side:   2,
			points: [][]int{{0, 0}, {1, 2}, {2, 0}, {2, 2}, {2, 1}},
			k:      4,
			want:   1,
		},
		{
			side:   2,
			points: [][]int{{0, 0}, {0, 1}, {0, 2}, {1, 2}, {2, 0}, {2, 2}, {2, 1}},
			k:      5,
			want:   1,
		},
	}
	for i, test := range tests {
		got := maxDistance3464(test.side, test.points, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
