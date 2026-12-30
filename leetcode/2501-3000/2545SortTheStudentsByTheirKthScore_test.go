package leetcode

import (
	"slices"
	"testing"
)

func TestLC2545Examples(t *testing.T) {
	tests := []struct {
		score [][]int
		k     int
		want  [][]int
	}{
		{
			score: [][]int{{10, 6, 9, 1}, {7, 5, 11, 2}, {4, 8, 3, 15}},
			k:     2,
			want:  [][]int{{7, 5, 11, 2}, {10, 6, 9, 1}, {4, 8, 3, 15}},
		},
		{
			score: [][]int{{3, 4}, {5, 6}},
			k:     0,
			want:  [][]int{{5, 6}, {3, 4}},
		},
	}
	for i, test := range tests {
		got := sortTheStudents(test.score, test.k)
		if !slices.EqualFunc(got, test.want, slices.Equal[[]int]) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
