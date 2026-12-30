package leetcode

import (
	"testing"
)

func TestLC1049Examples(t *testing.T) {
	tests := []struct {
		stones []int
		want   int
	}{
		{
			stones: []int{2, 7, 4, 1, 8, 1},
			want:   1,
		},
		{
			stones: []int{31, 26, 33, 21, 40},
			want:   5,
		},
	}
	for i, test := range tests {
		got := lastStoneWeightII(test.stones)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
