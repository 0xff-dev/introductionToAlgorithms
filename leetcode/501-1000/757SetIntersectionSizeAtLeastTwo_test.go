package leetcode

import (
	"testing"
)

func TestLC757Examples(t *testing.T) {
	tests := []struct {
		intervals [][]int
		want      int
	}{
		{
			intervals: [][]int{{1, 3}, {3, 7}, {8, 9}},
			want:      5,
		},
		{
			intervals: [][]int{{1, 3}, {1, 4}, {2, 5}, {3, 5}},
			want:      3,
		},
		{
			intervals: [][]int{{1, 2}, {2, 3}, {2, 4}, {4, 5}},
			want:      5,
		},
	}
	for i, test := range tests {
		got := intersectionSizeTwo(test.intervals)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
