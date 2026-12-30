package leetcode

import (
	"slices"
	"testing"
)

func TestLC970Examples(t *testing.T) {
	tests := []struct {
		x     int
		y     int
		bound int
		want  []int
	}{
		{
			x:     2,
			y:     3,
			bound: 10,
			want:  []int{2, 3, 4, 5, 7, 9, 10},
		},
		{
			x:     3,
			y:     5,
			bound: 15,
			want:  []int{2, 4, 6, 8, 10, 14},
		},
	}
	for i, test := range tests {
		got := powerfulIntegers(test.x, test.y, test.bound)
		slices.Sort(got)
		slices.Sort(test.want)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
