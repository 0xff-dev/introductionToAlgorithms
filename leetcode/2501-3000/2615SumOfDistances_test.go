package leetcode

import (
	"slices"
	"testing"
)

func TestLC2615Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want []int64
	}{
		{
			nums: []int{1, 3, 1, 1, 2},
			want: []int64{5, 0, 3, 4, 0},
		},
		{
			nums: []int{0, 5, 3},
			want: []int64{0, 0, 0},
		},
	}
	for i, test := range tests {
		got := distance2615(test.nums)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
