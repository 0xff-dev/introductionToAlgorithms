package leetcode

import (
	"testing"
)

func TestLC2818Examples(t *testing.T) {
	tests := []struct {
		nums []int
		k    int
		want int
	}{
		{
			nums: []int{8, 3, 9, 3, 8},
			k:    2,
			want: 81,
		},
		{
			nums: []int{19, 12, 14, 6, 10, 18},
			k:    3,
			want: 4788,
		},
	}
	for i, test := range tests {
		got := maximumScore2818(test.nums, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
