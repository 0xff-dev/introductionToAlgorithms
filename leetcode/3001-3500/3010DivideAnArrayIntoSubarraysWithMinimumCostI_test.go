package leetcode

import (
	"testing"
)

func TestLC3010Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, 2, 3, 12},
			want: 6,
		},
		{
			nums: []int{5, 4, 3},
			want: 12,
		},
		{
			nums: []int{10, 3, 1, 1},
			want: 12,
		},
	}
	for i, test := range tests {
		got := minimumCost3010(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
