package leetcode

import (
	"testing"
)

func TestLC1051Examples(t *testing.T) {
	tests := []struct {
		heights []int
		want    int
	}{
		{
			heights: []int{1, 1, 4, 2, 1, 3},
			want:    3,
		},
		{
			heights: []int{5, 1, 2, 3, 4},
			want:    5,
		},
		{
			heights: []int{1, 2, 3, 4, 5},
			want:    0,
		},
	}
	for i, test := range tests {
		got := heightChecker(test.heights)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
