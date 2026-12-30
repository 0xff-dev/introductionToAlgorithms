package leetcode

import (
	"slices"
	"testing"
)

func TestLC2089Examples(t *testing.T) {
	tests := []struct {
		nums   []int
		target int
		want   []int
	}{
		{
			nums:   []int{1, 2, 5, 2, 3},
			target: 2,
			want:   []int{1, 2},
		},
		{
			nums:   []int{1, 2, 5, 2, 3},
			target: 3,
			want:   []int{3},
		},
		{
			nums:   []int{1, 2, 5, 2, 3},
			target: 5,
			want:   []int{4},
		},
	}
	for i, test := range tests {
		got := targetIndices(test.nums, test.target)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
