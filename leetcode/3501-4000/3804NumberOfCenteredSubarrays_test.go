package leetcode

import (
	"testing"
)

func TestLC3804Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{-1, 1, 0},
			want: 5,
		},
		{
			nums: []int{2, -3},
			want: 2,
		},
	}
	for i, test := range tests {
		got := centeredSubarrays(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
