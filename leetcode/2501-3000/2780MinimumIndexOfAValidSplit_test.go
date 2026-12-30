package leetcode

import (
	"testing"
)

func TestLC2780Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, 2, 2, 2},
			want: 2,
		},
		{
			nums: []int{2, 1, 3, 1, 1, 1, 7, 1, 2, 1},
			want: 4,
		},
		{
			nums: []int{3, 3, 3, 3, 7, 2, 2},
			want: -1,
		},
	}
	for i, test := range tests {
		got := minimumIndex(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
