package leetcode

import (
	"testing"
)

func TestLC3947Examples(t *testing.T) {
	tests := []struct {
		items  [][]int
		budget int
		want   int
	}{
		{
			items:  [][]int{{1, 6}, {2, 4}, {3, 5}},
			budget: 19,
			want:   5,
		},
		{
			items:  [][]int{{2, 8}, {1, 10}, {6, 6}, {4, 12}, {5, 20}, {5, 17}},
			budget: 35,
			want:   7,
		},
	}
	for i, test := range tests {
		got := maximumSaleItems3947(test.items, test.budget)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
