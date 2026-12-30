package leetcode

import (
	"slices"
	"testing"
)

func TestLC2553Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want []int
	}{
		{
			nums: []int{13, 25, 83, 77},
			want: []int{1, 3, 2, 5, 8, 3, 7, 7},
		},
		{
			nums: []int{7, 1, 3, 9},
			want: []int{7, 1, 3, 9},
		},
	}
	for i, test := range tests {
		got := separateDigits(test.nums)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
