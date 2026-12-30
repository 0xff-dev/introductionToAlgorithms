package leetcode

import (
	"testing"
)

func TestLC3740Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, 2, 1, 1, 3},
			want: 6,
		},
		{
			nums: []int{1, 1, 2, 3, 2, 1, 2},
			want: 8,
		},
		{
			nums: []int{1},
			want: -1,
		},
	}
	for i, test := range tests {
		got := minimumDistance3740(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
