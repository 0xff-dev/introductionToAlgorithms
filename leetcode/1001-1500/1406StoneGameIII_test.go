package leetcode

import (
	"testing"
)

func TestLC1406Examples(t *testing.T) {
	tests := []struct {
		stoneValue []int
		want       string
	}{
		{
			stoneValue: []int{1, 2, 3, 7},
			want:       "Bob",
		},
		{
			stoneValue: []int{1, 2, 3, -9},
			want:       "Alice",
		},
		{
			stoneValue: []int{1, 2, 3, 6},
			want:       "Tie",
		},
	}
	for i, test := range tests {
		got := stoneGameIII(test.stoneValue)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
