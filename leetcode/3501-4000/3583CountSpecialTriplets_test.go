package leetcode

import (
	"testing"
)

func TestLC3583Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{6, 3, 6},
			want: 1,
		},
		{
			nums: []int{0, 1, 0, 0},
			want: 1,
		},
		{
			nums: []int{8, 4, 2, 8, 4},
			want: 2,
		},
	}
	for i, test := range tests {
		got := specialTriplets(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
