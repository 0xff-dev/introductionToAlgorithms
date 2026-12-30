package leetcode

import (
	"testing"
)

func TestLC2285Examples(t *testing.T) {
	tests := []struct {
		n     int
		roads [][]int
		want  int64
	}{
		{
			n:     5,
			roads: [][]int{{0, 1}, {1, 2}, {2, 3}, {0, 2}, {1, 3}, {2, 4}},
			want:  43,
		},
		{
			n:     5,
			roads: [][]int{{0, 3}, {2, 4}, {1, 3}},
			want:  20,
		},
	}
	for i, test := range tests {
		got := maximumImportance(test.n, test.roads)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
