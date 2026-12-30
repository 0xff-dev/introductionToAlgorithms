package leetcode

import (
	"testing"
)

func TestLC1583Examples(t *testing.T) {
	tests := []struct {
		n           int
		preferences [][]int
		pairs       [][]int
		want        int
	}{
		{
			n:           4,
			preferences: [][]int{{1, 2, 3}, {3, 2, 0}, {3, 1, 0}, {1, 2, 0}},
			pairs:       [][]int{{0, 1}, {2, 3}},
			want:        2,
		},
		{
			n:           2,
			preferences: [][]int{{1}, {0}},
			pairs:       [][]int{{1, 0}},
			want:        0,
		},
		{
			n:           4,
			preferences: [][]int{{1, 3, 2}, {2, 3, 0}, {1, 3, 0}, {0, 2, 1}},
			pairs:       [][]int{{1, 3}, {0, 2}},
			want:        4,
		},
	}
	for i, test := range tests {
		got := unhappyFriends(test.n, test.preferences, test.pairs)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
