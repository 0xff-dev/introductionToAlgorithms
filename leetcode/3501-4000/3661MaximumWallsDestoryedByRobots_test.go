package leetcode

import (
	"testing"
)

func TestLC3661Examples(t *testing.T) {
	tests := []struct {
		robots   []int
		distance []int
		walls    []int
		want     int
	}{
		{
			robots:   []int{4},
			distance: []int{3},
			walls:    []int{1, 10},
			want:     1,
		},
		{
			robots:   []int{10, 2},
			distance: []int{5, 1},
			walls:    []int{5, 2, 7},
			want:     3,
		},
		{
			robots:   []int{1, 2},
			distance: []int{100, 1},
			walls:    []int{10},
			want:     0,
		},
	}
	for i, test := range tests {
		got := maxWalls(test.robots, test.distance, test.walls)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
