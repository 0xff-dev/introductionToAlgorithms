package leetcode

import (
	"slices"
	"testing"
)

func TestLC1606Examples(t *testing.T) {
	tests := []struct {
		k       int
		arrival []int
		load    []int
		want    []int
	}{
		{
			k:       3,
			arrival: []int{1, 2, 3, 4, 5},
			load:    []int{5, 2, 3, 3, 3},
			want:    []int{1},
		},
		{
			k:       3,
			arrival: []int{1, 2, 3, 4},
			load:    []int{1, 2, 1, 2},
			want:    []int{0},
		},
		{
			k:       3,
			arrival: []int{1, 2, 3},
			load:    []int{10, 12, 11},
			want:    []int{0, 1, 2},
		},
	}
	for i, test := range tests {
		got := busiestServers(test.k, test.arrival, test.load)
		slices.Sort(got)
		slices.Sort(test.want)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
