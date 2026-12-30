package leetcode

import (
	"slices"
	"testing"
)

func TestLC1900Examples(t *testing.T) {
	tests := []struct {
		n            int
		firstPlayer  int
		secondPlayer int
		want         []int
	}{
		{
			n:            11,
			firstPlayer:  2,
			secondPlayer: 4,
			want:         []int{3, 4},
		},
		{
			n:            5,
			firstPlayer:  1,
			secondPlayer: 5,
			want:         []int{1, 1},
		},
	}
	for i, test := range tests {
		got := earliestAndLatest(test.n, test.firstPlayer, test.secondPlayer)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
