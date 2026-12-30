package leetcode

import (
	"testing"
)

func TestLC2029Examples(t *testing.T) {
	tests := []struct {
		stones []int
		want   bool
	}{
		{
			stones: []int{2, 1},
			want:   true,
		},
		{
			stones: []int{2},
			want:   false,
		},
		{
			stones: []int{5, 1, 2, 4, 3},
			want:   false,
		},
	}
	for i, test := range tests {
		got := stoneGameIX(test.stones)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
