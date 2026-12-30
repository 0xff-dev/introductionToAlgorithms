package leetcode

import (
	"testing"
)

func TestLC3789Examples(t *testing.T) {
	tests := []struct {
		cost1    int
		cost2    int
		costBoth int
		need1    int
		need2    int
		want     int64
	}{
		{
			cost1:    3,
			cost2:    2,
			costBoth: 1,
			need1:    3,
			need2:    2,
			want:     3,
		},
		{
			cost1:    5,
			cost2:    4,
			costBoth: 15,
			need1:    2,
			need2:    3,
			want:     22,
		},
		{
			cost1:    5,
			cost2:    4,
			costBoth: 15,
			need1:    0,
			need2:    0,
			want:     0,
		},
	}
	for i, test := range tests {
		got := minimumCost3789(test.cost1, test.cost2, test.costBoth, test.need1, test.need2)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
