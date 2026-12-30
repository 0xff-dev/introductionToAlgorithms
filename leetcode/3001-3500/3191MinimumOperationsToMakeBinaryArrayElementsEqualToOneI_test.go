package leetcode

import (
	"testing"
)

func TestLC3191Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{0, 1, 1, 1, 0, 0},
			want: 3,
		},
		{
			nums: []int{0, 1, 1, 1},
			want: -1,
		},
	}
	for i, test := range tests {
		got := minOperations3191(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
