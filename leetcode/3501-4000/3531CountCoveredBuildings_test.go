package leetcode

import (
	"testing"
)

func TestLC3531Examples(t *testing.T) {
	tests := []struct {
		n         int
		buildings [][]int
		want      int
	}{
		{
			n:         3,
			buildings: [][]int{{1, 2}, {2, 2}, {3, 2}, {2, 1}, {2, 3}},
			want:      1,
		},
		{
			n:         3,
			buildings: [][]int{{1, 1}, {1, 2}, {2, 1}, {2, 2}},
			want:      0,
		},
		{
			n:         5,
			buildings: [][]int{{1, 3}, {3, 2}, {3, 3}, {3, 5}, {5, 3}},
			want:      1,
		},
	}
	for i, test := range tests {
		got := countCoveredBuildings(test.n, test.buildings)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
