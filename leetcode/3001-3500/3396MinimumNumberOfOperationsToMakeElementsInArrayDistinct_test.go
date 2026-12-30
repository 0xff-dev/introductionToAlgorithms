package leetcode

import (
	"testing"
)

func TestLC3396Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, 2, 3, 4, 2, 3, 3, 5, 7},
			want: 2,
		},
	}
	for i, test := range tests {
		got := minimumOperations3396(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
