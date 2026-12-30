package leetcode

import (
	"slices"
	"testing"
)

func TestLC957Examples(t *testing.T) {
	for i, test := range []struct {
		cells []int
		n     int
		want  []int
	}{
		{
			cells: []int{0, 1, 0, 1, 1, 0, 0, 1},
			n:     7,
			want:  []int{0, 0, 1, 1, 0, 0, 0, 0},
		},
		{
			cells: []int{1, 0, 0, 1, 0, 0, 1, 0},
			n:     1000000000,
			want:  []int{0, 0, 1, 1, 1, 1, 1, 0},
		},
	} {
		got := prisonAfterNDays(test.cells, test.n)
		want := test.want
		if !slices.Equal(got, want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
