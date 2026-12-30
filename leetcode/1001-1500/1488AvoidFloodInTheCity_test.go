package leetcode

import (
	"slices"
	"testing"
)

func TestLC1488Examples(t *testing.T) {
	tests := []struct {
		rains []int
		want  []int
	}{
		{
			rains: []int{1, 2, 3, 4},
			want:  []int{-1, -1, -1, -1},
		},
		{
			rains: []int{1, 2, 0, 0, 2, 1},
			want:  []int{-1, -1, 2, 1, -1, -1},
		},
		{
			rains: []int{1, 2, 0, 1, 2},
			want:  []int{},
		},
	}
	for i, test := range tests {
		got := avoidFlood(test.rains)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
