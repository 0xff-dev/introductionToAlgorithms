package leetcode

import "testing"

func TestLC789Examples(t *testing.T) {
	for i, test := range []struct {
		ghosts [][]int
		target []int
		want   bool
	}{
		{
			ghosts: [][]int{{1, 0}, {0, 3}},
			target: []int{0, 1},
			want:   true,
		},
		{
			ghosts: [][]int{{1, 0}},
			target: []int{2, 0},
			want:   false,
		},
		{
			ghosts: [][]int{{2, 0}},
			target: []int{1, 0},
			want:   false,
		},
	} {
		got := escapeGhosts(test.ghosts, test.target)
		want := test.want
		if got != want {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
