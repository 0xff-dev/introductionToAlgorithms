package leetcode

import (
	"slices"
	"testing"
)

func TestLC2523Examples(t *testing.T) {
	tests := []struct {
		left  int
		right int
		want  []int
	}{
		{
			left:  10,
			right: 19,
			want:  []int{11, 13},
		},
		{
			left:  4,
			right: 6,
			want:  []int{-1, -1},
		},
	}
	for i, test := range tests {
		got := closestPrimes(test.left, test.right)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
