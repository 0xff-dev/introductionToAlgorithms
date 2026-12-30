package leetcode

import (
	"slices"
	"testing"
)

func TestLC2974Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want []int
	}{
		{
			nums: []int{5, 4, 2, 3},
			want: []int{3, 2, 5, 4},
		},
		{
			nums: []int{2, 5},
			want: []int{5, 2},
		},
	}
	for i, test := range tests {
		got := numberGame(test.nums)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
