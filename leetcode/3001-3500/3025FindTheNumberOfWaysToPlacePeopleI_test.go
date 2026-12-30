package leetcode

import (
	"testing"
)

func TestLC3025Examples(t *testing.T) {
	tests := []struct {
		points [][]int
		want   int
	}{
		{
			points: [][]int{{1, 1}, {2, 2}, {3, 3}},
			want:   0,
		},
		{
			points: [][]int{{6, 2}, {4, 4}, {2, 6}},
			want:   2,
		},
		{
			points: [][]int{{3, 1}, {1, 3}, {1, 1}},
			want:   2,
		},
	}
	for i, test := range tests {
		got := numberOfPairs(test.points)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
