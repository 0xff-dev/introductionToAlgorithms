package leetcode

import (
	"slices"
	"testing"
)

func TestLC1475Examples(t *testing.T) {
	tests := []struct {
		prices []int
		want   []int
	}{
		{
			prices: []int{8, 4, 6, 2, 3},
			want:   []int{4, 2, 4, 2, 3},
		},
		{
			prices: []int{1, 2, 3, 4, 5},
			want:   []int{1, 2, 3, 4, 5},
		},
		{
			prices: []int{10, 1, 1, 6},
			want:   []int{9, 0, 1, 6},
		},
	}
	for i, test := range tests {
		got := finalPrices(test.prices)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
