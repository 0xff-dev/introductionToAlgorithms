package leetcode

import (
	"testing"
)

func TestLC3392Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, 2, 1, 4, 1},
			want: 1,
		},
		{
			nums: []int{1, 1, 1},
			want: 0,
		},
	}
	for i, test := range tests {
		got := countSubarrays3392(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
