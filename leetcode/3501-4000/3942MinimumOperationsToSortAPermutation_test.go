package leetcode

import (
	"testing"
)

func TestLC3942Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{0, 2, 1},
			want: 2,
		},
		{
			nums: []int{1, 0, 2},
			want: 2,
		},
		{
			nums: []int{2, 0, 1, 3},
			want: -1,
		},
	}
	for i, test := range tests {
		got := minOperations3942(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
