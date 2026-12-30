package leetcode

import (
	"testing"
)

func TestLC2144Examples(t *testing.T) {
	tests := []struct {
		cost []int
		want int
	}{
		{
			cost: []int{1, 2, 3},
			want: 5,
		},
		{
			cost: []int{6, 5, 7, 9, 2, 2},
			want: 23,
		},
		{
			cost: []int{5, 5},
			want: 10,
		},
	}
	for i, test := range tests {
		got := minimumCost2144(test.cost)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
