package leetcode

import (
	"testing"
)

func TestLC1733Examples(t *testing.T) {
	tests := []struct {
		n           int
		languages   [][]int
		friendships [][]int
		want        int
	}{
		{
			n:           2,
			languages:   [][]int{{1}, {2}, {1, 2}},
			friendships: [][]int{{1, 2}, {1, 3}, {2, 3}},
			want:        1,
		},
		{
			n:           3,
			languages:   [][]int{{2}, {1, 3}, {1, 2}, {3}},
			friendships: [][]int{{1, 4}, {1, 2}, {3, 4}, {2, 3}},
			want:        2,
		},
	}
	for i, test := range tests {
		got := minimumTeachings(test.n, test.languages, test.friendships)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
