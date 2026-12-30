package leetcode

import (
	"slices"
	"testing"
)

func TestLC1276Examples(t *testing.T) {
	tests := []struct {
		tomatoSlices int
		cheeseSlices int
		want         []int
	}{
		{
			tomatoSlices: 16,
			cheeseSlices: 7,
			want:         []int{1, 6},
		},
		{
			tomatoSlices: 17,
			cheeseSlices: 4,
			want:         []int{},
		},
		{
			tomatoSlices: 4,
			cheeseSlices: 17,
			want:         []int{},
		},
	}
	for i, test := range tests {
		got := numOfBurgers(test.tomatoSlices, test.cheeseSlices)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
