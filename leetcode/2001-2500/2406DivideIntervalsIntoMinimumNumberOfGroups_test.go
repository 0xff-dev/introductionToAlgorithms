package leetcode

import (
	"testing"
)

func TestLC2406Examples(t *testing.T) {
	tests := []struct {
		intervals [][]int
		want      int
	}{
		{
			intervals: [][]int{{5, 10}, {6, 8}, {1, 5}, {2, 3}, {1, 10}},
			want:      3,
		},
		{
			intervals: [][]int{{1, 3}, {5, 6}, {8, 10}, {11, 13}},
			want:      1,
		},
	}
	for i, test := range tests {
		got := minGroups(test.intervals)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
