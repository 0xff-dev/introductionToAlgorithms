package leetcode

import (
	"testing"
)

func TestLC3011Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want bool
	}{
		{
			nums: []int{8, 4, 2, 30, 15},
			want: true,
		},
		{
			nums: []int{1, 2, 3, 4, 5},
			want: true,
		},
		{
			nums: []int{3, 16, 8, 4, 2},
			want: false,
		},
	}
	for i, test := range tests {
		got := canSortArray(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
