package leetcode

import (
	"slices"
	"testing"
)

func TestLC3069Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want []int
	}{
		{
			nums: []int{2, 1, 3},
			want: []int{2, 3, 1},
		},
		{
			nums: []int{5, 4, 3, 8},
			want: []int{5, 3, 4, 8},
		},
	}
	for i, test := range tests {
		got := resultArray(test.nums)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
