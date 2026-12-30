package leetcode

import (
	"testing"
)

func TestLC3363Examples(t *testing.T) {
	tests := []struct {
		fruits [][]int
		want   int
	}{
		{
			fruits: [][]int{{1, 2, 3, 4}, {5, 6, 8, 7}, {9, 10, 11, 12}, {13, 14, 15, 16}},
			want:   100,
		},
		{
			fruits: [][]int{{1, 1}, {1, 1}},
			want:   4,
		},
	}
	for i, test := range tests {
		got := maxCollectedFruits(test.fruits)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
