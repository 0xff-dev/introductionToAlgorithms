package leetcode

import (
	"testing"
)

func TestLC3100Examples(t *testing.T) {
	tests := []struct {
		numBottles  int
		numExchange int
		want        int
	}{
		{
			numBottles:  13,
			numExchange: 6,
			want:        15,
		},
		{
			numBottles:  10,
			numExchange: 3,
			want:        13,
		},
	}
	for i, test := range tests {
		got := maxBottlesDrunk(test.numBottles, test.numExchange)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
