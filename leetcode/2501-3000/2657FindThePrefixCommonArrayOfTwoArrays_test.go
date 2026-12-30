package leetcode

import (
	"slices"
	"testing"
)

func TestLC2657Examples(t *testing.T) {
	tests := []struct {
		A    []int
		B    []int
		want []int
	}{
		{
			A:    []int{1, 3, 2, 4},
			B:    []int{3, 1, 2, 4},
			want: []int{0, 2, 3, 4},
		},
		{
			A:    []int{2, 3, 1},
			B:    []int{3, 1, 2},
			want: []int{0, 1, 3},
		},
	}
	for i, test := range tests {
		got := findThePrefixCommonArray(test.A, test.B)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
