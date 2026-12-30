package leetcode

import (
	"slices"
	"testing"
)

func TestLC2197Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want []int
	}{
		{
			nums: []int{6, 4, 3, 2, 7, 6, 2},
			want: []int{12, 7, 6},
		},
		{
			nums: []int{2, 2, 1, 1, 3, 3, 3},
			want: []int{2, 1, 1, 3},
		},
	}
	for i, test := range tests {
		got := replaceNonCoprimes(test.nums)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
