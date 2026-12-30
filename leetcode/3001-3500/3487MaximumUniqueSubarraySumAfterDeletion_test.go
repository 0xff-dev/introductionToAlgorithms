package leetcode

import (
	"testing"
)

func TestLC3487Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, 2, 3, 4, 5},
			want: 15,
		},
	}
	for i, test := range tests {
		got := maxSum3487(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
