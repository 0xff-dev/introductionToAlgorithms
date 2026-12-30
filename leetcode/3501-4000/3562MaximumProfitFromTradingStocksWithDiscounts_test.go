package leetcode

import (
	"testing"
)

func TestLC3562Examples(t *testing.T) {
	tests := []struct {
		n         int
		present   []int
		future    []int
		hierarchy [][]int
		budget    int
		want      int
	}{
		{
			n:         2,
			present:   []int{1, 2},
			future:    []int{4, 3},
			hierarchy: [][]int{{1, 2}},
			budget:    3,
			want:      5,
		},
		{
			n:         2,
			present:   []int{3, 4},
			future:    []int{5, 8},
			hierarchy: [][]int{{1, 2}},
			budget:    4,
			want:      4,
		},
	}
	for i, test := range tests {
		got := maxProfit3562(test.n, test.present, test.future, test.hierarchy, test.budget)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
