package leetcode

import (
	"testing"
)

func TestLC1872Examples(t *testing.T) {
	tests := []struct {
		stones []int
		want   int
	}{
		{
			stones: []int{-1, 2, -3, 4, -5},
			want:   5,
		},
		{
			stones: []int{7, -6, 5, 10, 5, -2, -6},
			want:   13,
		},
		{
			stones: []int{-10, -12},
			want:   -22,
		},
	}
	for i, test := range tests {
		got := stoneGameVIII(test.stones)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
