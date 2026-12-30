package leetcode

import (
	"testing"
)

func TestLC1563Examples(t *testing.T) {
	tests := []struct {
		stoneValue []int
		want       int
	}{
		{
			stoneValue: []int{6, 2, 3, 4, 5, 5},
			want:       18,
		},
		{
			stoneValue: []int{7, 7, 7, 7, 7, 7, 7},
			want:       28,
		},
		{
			stoneValue: []int{4},
			want:       0,
		},
	}
	for i, test := range tests {
		got := stoneGameV(test.stoneValue)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
