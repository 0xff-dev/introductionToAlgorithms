package leetcode

import (
	"slices"
	"testing"
)

func TestLC950Examples(t *testing.T) {
	tests := []struct {
		deck []int
		want []int
	}{
		{
			deck: []int{17, 13, 11, 2, 3, 5, 7},
			want: []int{2, 13, 3, 11, 5, 17, 7},
		},
		{
			deck: []int{1, 1000},
			want: []int{1, 1000},
		},
	}
	for i, test := range tests {
		got := deckRevealedIncreasing(test.deck)
		slices.Sort(got)
		slices.Sort(test.want)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
