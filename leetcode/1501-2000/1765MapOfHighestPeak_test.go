package leetcode

import (
	"slices"
	"testing"
)

func TestLC1765Examples(t *testing.T) {
	tests := []struct {
		isWater [][]int
		want    [][]int
	}{
		{
			isWater: [][]int{{0, 1}, {0, 0}},
			want:    [][]int{{1, 0}, {2, 1}},
		},
		{
			isWater: [][]int{{0, 0, 1}, {1, 0, 0}, {0, 0, 0}},
			want:    [][]int{{1, 1, 0}, {0, 1, 1}, {1, 2, 2}},
		},
	}
	for i, test := range tests {
		got := highestPeak(test.isWater)
		if !slices.EqualFunc(got, test.want, slices.Equal[[]int]) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
