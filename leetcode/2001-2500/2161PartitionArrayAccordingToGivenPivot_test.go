package leetcode

import (
	"slices"
	"testing"
)

func TestLC2161Examples(t *testing.T) {
	tests := []struct {
		nums  []int
		pivot int
		want  []int
	}{
		{
			nums:  []int{9, 12, 5, 10, 14, 3, 10},
			pivot: 10,
			want:  []int{9, 5, 3, 10, 10, 12, 14},
		},
		{
			nums:  []int{-3, 4, 3, 2},
			pivot: 2,
			want:  []int{-3, 2, 4, 3},
		},
	}
	for i, test := range tests {
		got := pivotArray(test.nums, test.pivot)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
