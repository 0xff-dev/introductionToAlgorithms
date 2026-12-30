package leetcode

import (
	"testing"
)

func TestLC3000Examples(t *testing.T) {
	tests := []struct {
		dimensions [][]int
		want       int
	}{
		{
			dimensions: [][]int{{9, 3}, {8, 6}},
			want:       48,
		},
		{
			dimensions: [][]int{{3, 4}, {4, 3}},
			want:       12,
		},
	}
	for i, test := range tests {
		got := areaOfMaxDiagonal(test.dimensions)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
