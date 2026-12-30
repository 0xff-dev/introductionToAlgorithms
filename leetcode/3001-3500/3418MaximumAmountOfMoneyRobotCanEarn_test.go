package leetcode

import (
	"testing"
)

func TestLC3418Examples(t *testing.T) {
	tests := []struct {
		coins [][]int
		want  int
	}{
		{
			coins: [][]int{{0, 1, -1}, {1, -2, 3}, {2, -3, 4}},
			want:  8,
		},
		{
			coins: [][]int{{10, 10, 10}, {10, 10, 10}},
			want:  40,
		},
	}
	for i, test := range tests {
		got := maximumAmount(test.coins)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
