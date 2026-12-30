package leetcode

import (
	"testing"
)

func TestLC3208Examples(t *testing.T) {
	tests := []struct {
		colors []int
		k      int
		want   int
	}{
		{
			colors: []int{0, 1, 0, 1, 0},
			k:      3,
			want:   3,
		},
		{
			colors: []int{0, 1, 0, 0, 1, 0, 1},
			k:      6,
			want:   2,
		},
		{
			colors: []int{1, 1, 0, 1},
			k:      4,
			want:   0,
		},
	}
	for i, test := range tests {
		got := numberOfAlternatingGroups(test.colors, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
