package leetcode

import (
	"testing"
)

func TestLC2560Examples(t *testing.T) {
	tests := []struct {
		nums []int
		k    int
		want int
	}{
		{
			nums: []int{2, 3, 5, 9},
			k:    2,
			want: 5,
		},
		{
			nums: []int{2, 7, 9, 3, 1},
			k:    2,
			want: 2,
		},
	}
	for i, test := range tests {
		got := minCapability(test.nums, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
