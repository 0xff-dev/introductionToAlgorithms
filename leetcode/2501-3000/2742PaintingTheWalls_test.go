package leetcode

import (
	"testing"
)

func TestLC2742Examples(t *testing.T) {
	tests := []struct {
		cost []int
		time []int
		want int
	}{
		{
			cost: []int{1, 2, 3, 2},
			time: []int{1, 2, 3, 2},
			want: 3,
		},
		{
			cost: []int{2, 3, 4, 2},
			time: []int{1, 1, 1, 1},
			want: 4,
		},
	}
	for i, test := range tests {
		got := paintWalls(test.cost, test.time)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
