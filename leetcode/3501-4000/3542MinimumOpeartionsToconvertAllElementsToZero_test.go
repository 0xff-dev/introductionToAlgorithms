package leetcode

import (
	"testing"
)

func TestLC3542Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{0, 2},
			want: 1,
		},
		{
			nums: []int{3, 1, 2, 1},
			want: 3,
		},
		{
			nums: []int{1, 2, 1, 2, 1, 2},
			want: 4,
		},
	}
	for i, test := range tests {
		got := minOperations3542(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
