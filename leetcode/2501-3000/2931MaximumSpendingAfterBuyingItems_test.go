package leetcode

import (
	"testing"
)

func TestLC2931Examples(t *testing.T) {
	tests := []struct {
		values [][]int
		want   int64
	}{
		{
			values: [][]int{{8, 5, 2}, {6, 4, 1}, {9, 7, 3}},
			want:   285,
		},
		{
			values: [][]int{{10, 8, 6, 4, 2}, {9, 7, 5, 3, 2}},
			want:   386,
		},
	}
	for i, test := range tests {
		got := maxSpending(test.values)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
