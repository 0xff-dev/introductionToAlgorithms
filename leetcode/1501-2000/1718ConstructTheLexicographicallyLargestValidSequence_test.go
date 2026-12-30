package leetcode

import (
	"slices"
	"testing"
)

func TestLC1718Examples(t *testing.T) {
	tests := []struct {
		n    int
		want []int
	}{
		{
			n:    3,
			want: []int{3, 1, 2, 3, 2},
		},
		{
			n:    5,
			want: []int{5, 3, 1, 4, 3, 5, 2, 4, 2},
		},
	}
	for i, test := range tests {
		got := constructDistancedSequence(test.n)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
