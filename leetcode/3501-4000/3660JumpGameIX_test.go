package leetcode

import (
	"slices"
	"testing"
)

func TestLC3660Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want []int
	}{
		{
			nums: []int{2, 1, 3},
			want: []int{2, 2, 3},
		},
		{
			nums: []int{2, 3, 1},
			want: []int{3, 3, 3},
		},
	}
	for i, test := range tests {
		got := maxValue3660(test.nums)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
