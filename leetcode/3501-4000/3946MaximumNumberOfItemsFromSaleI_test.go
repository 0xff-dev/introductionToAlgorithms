package leetcode

import (
	"testing"
)

func TestLC3946Examples(t *testing.T) {
	tests := []struct {
		items  [][]int
		budget int
		want   int
	}{
		{
			items:  [][]int{{6, 2}, {2, 6}, {3, 4}},
			budget: 9,
			want:   4,
		},
		{
			items:  [][]int{{2, 4}, {3, 2}, {4, 1}, {6, 4}, {12, 4}},
			budget: 8,
			want:   10,
		},
	}
	for i, test := range tests {
		got := maximumSaleItems(test.items, test.budget)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
