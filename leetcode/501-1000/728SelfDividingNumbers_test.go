package leetcode

import (
	"slices"
	"testing"
)

func TestLC728Examples(t *testing.T) {
	tests := []struct {
		left  int
		right int
		want  []int
	}{
		{
			left:  1,
			right: 22,
			want:  []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 15, 22},
		},
		{
			left:  47,
			right: 85,
			want:  []int{48, 55, 66, 77},
		},
	}
	for i, test := range tests {
		got := selfDividingNumbers(test.left, test.right)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
