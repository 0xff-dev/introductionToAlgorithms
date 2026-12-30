package leetcode

import (
	"testing"
)

func TestLC3620Examples(t *testing.T) {
	tests := []struct {
		edges  [][]int
		online []bool
		k      int64
		want   int
	}{
		{
			edges:  [][]int{{0, 1, 5}, {1, 3, 10}, {0, 2, 3}, {2, 3, 4}},
			online: []bool{true, true, true, true},
			k:      10,
			want:   3,
		},
		{
			edges:  [][]int{{0, 1, 7}, {1, 4, 5}, {0, 2, 6}, {2, 3, 6}, {3, 4, 2}, {2, 4, 6}},
			online: []bool{true, true, true, false, true},
			k:      12,
			want:   6,
		},
	}
	for i, test := range tests {
		got := findMaxPathScore(test.edges, test.online, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
