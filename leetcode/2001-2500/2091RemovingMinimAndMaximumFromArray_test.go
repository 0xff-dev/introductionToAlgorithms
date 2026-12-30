package leetcode

import (
	"testing"
)

func TestLC2091Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{2, 10, 7, 5, 4, 1, 8, 6},
			want: 5,
		},
		{
			nums: []int{0, -4, 19, 1, 8, -2, -3, 5},
			want: 3,
		},
		{
			nums: []int{101},
			want: 1,
		},
	}
	for i, test := range tests {
		got := minimumDeletions2091(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
