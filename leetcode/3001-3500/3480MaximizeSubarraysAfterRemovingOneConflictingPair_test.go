package leetcode

import (
	"testing"
)

func TestLC3480Examples(t *testing.T) {
	tests := []struct {
		n                int
		conflictingPairs [][]int
		want             int64
	}{
		{
			n:                4,
			conflictingPairs: [][]int{{2, 3}, {1, 4}},
			want:             9,
		},
		{
			n:                5,
			conflictingPairs: [][]int{{1, 2}, {2, 5}, {3, 5}},
			want:             12,
		},
	}
	for i, test := range tests {
		got := maxSubarrays(test.n, test.conflictingPairs)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
