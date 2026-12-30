package leetcode

import (
	"testing"
)

func TestLC1984Examples(t *testing.T) {
	tests := []struct {
		nums []int
		k    int
		want int
	}{
		{
			nums: []int{90},
			k:    1,
			want: 0,
		},
		{
			nums: []int{9, 4, 1, 7},
			k:    2,
			want: 2,
		},
	}
	for i, test := range tests {
		got := minimumDifference1984(test.nums, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
