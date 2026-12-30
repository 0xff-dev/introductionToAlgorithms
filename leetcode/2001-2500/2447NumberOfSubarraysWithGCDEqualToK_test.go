package leetcode

import (
	"testing"
)

func TestLC2447Examples(t *testing.T) {
	tests := []struct {
		nums []int
		k    int
		want int
	}{
		{
			nums: []int{9, 3, 1, 2, 6, 3},
			k:    3,
			want: 4,
		},
		{
			nums: []int{4},
			k:    7,
			want: 0,
		},
	}
	for i, test := range tests {
		got := subarrayGCD(test.nums, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
