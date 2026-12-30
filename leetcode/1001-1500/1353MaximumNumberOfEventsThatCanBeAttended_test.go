package leetcode

import (
	"testing"
)

func TestLC1353Examples(t *testing.T) {
	tests := []struct {
		events [][]int
		want   int
	}{
		{
			events: [][]int{{1, 2}, {2, 3}, {3, 4}},
			want:   3,
		},
		{
			events: [][]int{{1, 2}, {2, 3}, {3, 4}, {1, 2}},
			want:   4,
		},
	}
	for i, test := range tests {
		got := maxEvents(test.events)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
