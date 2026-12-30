package leetcode

import "testing"

func TestLC773Examples(t *testing.T) {
	for i, test := range []struct {
		board [][]int
		want  int
	}{
		{
			board: [][]int{{1, 2, 3}, {4, 0, 5}},
			want:  1,
		},
		{
			board: [][]int{{1, 2, 3}, {5, 4, 0}},
			want:  -1,
		},
		{
			board: [][]int{{4, 1, 2}, {5, 0, 3}},
			want:  5,
		},
	} {
		got := slidingPuzzle(test.board)
		want := test.want
		if got != want {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
