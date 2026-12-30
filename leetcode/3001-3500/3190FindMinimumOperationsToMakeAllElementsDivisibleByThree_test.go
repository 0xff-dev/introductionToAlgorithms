package leetcode

import (
	"testing"
)

func TestLC3190Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, 2, 3, 4},
			want: 3,
		},
		{
			nums: []int{3, 6, 9},
			want: 0,
		},
	}
	for i, test := range tests {
		got := minimumOperations3190(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
