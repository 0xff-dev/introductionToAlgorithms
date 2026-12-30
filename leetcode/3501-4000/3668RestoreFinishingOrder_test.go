package leetcode

import (
	"slices"
	"testing"
)

func TestLC3668Examples(t *testing.T) {
	tests := []struct {
		order   []int
		friends []int
		want    []int
	}{
		{
			order:   []int{3, 1, 2, 5, 4},
			friends: []int{1, 3, 4},
			want:    []int{3, 1, 4},
		},
		{
			order:   []int{1, 4, 5, 3, 2},
			friends: []int{2, 5},
			want:    []int{5, 2},
		},
	}
	for i, test := range tests {
		got := recoverOrder(test.order, test.friends)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
