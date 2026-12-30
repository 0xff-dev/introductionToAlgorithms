package leetcode

import (
	"testing"
)

func TestLC1128Examples(t *testing.T) {
	tests := []struct {
		dominoes [][]int
		want     int
	}{
		{
			dominoes: [][]int{{1, 2}, {2, 1}, {3, 4}, {5, 6}},
			want:     1,
		},
		{
			dominoes: [][]int{{1, 2}, {1, 2}, {1, 1}, {1, 2}, {2, 2}},
			want:     3,
		},
	}
	for i, test := range tests {
		got := numEquivDominoPairs(test.dominoes)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
