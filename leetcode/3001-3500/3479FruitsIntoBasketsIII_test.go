package leetcode

import (
	"testing"
)

func TestLC3479Examples(t *testing.T) {
	tests := []struct {
		fruits  []int
		baskets []int
		want    int
	}{
		{
			fruits:  []int{4, 2, 5},
			baskets: []int{3, 5, 4},
			want:    1,
		},
		{
			fruits:  []int{3, 6, 1},
			baskets: []int{6, 4, 7},
			want:    0,
		},
	}
	for i, test := range tests {
		got := numOfUnplacedFruits3479(test.fruits, test.baskets)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
