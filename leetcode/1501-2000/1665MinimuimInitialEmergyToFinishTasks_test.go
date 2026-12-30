package leetcode

import (
	"testing"
)

func TestLC1665Examples(t *testing.T) {
	tests := []struct {
		tasks [][]int
		want  int
	}{
		{
			tasks: [][]int{{1, 2}, {2, 4}, {4, 8}},
			want:  8,
		},
		{
			tasks: [][]int{{1, 3}, {2, 4}, {10, 11}, {10, 12}, {8, 9}},
			want:  32,
		},
		{
			tasks: [][]int{{1, 7}, {2, 8}, {3, 9}, {4, 10}, {5, 11}, {6, 12}},
			want:  27,
		},
	}
	for i, test := range tests {
		got := minimumEffort(test.tasks)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
