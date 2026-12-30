package leetcode

import (
	"testing"
)

func TestLC3249Examples(t *testing.T) {
	tests := []struct {
		edges [][]int
		want  int
	}{
		{
			edges: [][]int{{0, 1}, {0, 2}, {1, 3}, {1, 4}, {2, 5}, {2, 6}},
			want:  7,
		},
		{
			edges: [][]int{{0, 1}, {1, 2}, {2, 3}, {3, 4}, {0, 5}, {1, 6}, {2, 7}, {3, 8}},
			want:  6,
		},
		{
			edges: [][]int{{0, 1}, {1, 2}, {1, 3}, {1, 4}, {0, 5}, {5, 6}, {6, 7}, {7, 8}, {0, 9}, {9, 10}, {9, 12}, {10, 11}},
			want:  12,
		},
	}
	for i, test := range tests {
		got := countGoodNodes(test.edges)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
