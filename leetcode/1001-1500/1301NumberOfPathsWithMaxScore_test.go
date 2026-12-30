package leetcode

import (
	"slices"
	"testing"
)

func TestLC1301Examples(t *testing.T) {
	tests := []struct {
		board []string
		want  []int
	}{
		{
			board: []string{"E23", "2X2", "12S"},
			want:  []int{7, 1},
		},
		{
			board: []string{"E12", "1X1", "21S"},
			want:  []int{4, 2},
		},
		{
			board: []string{"E11", "XXX", "11S"},
			want:  []int{0, 0},
		},
	}
	for i, test := range tests {
		got := pathsWithMaxScore(test.board)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
