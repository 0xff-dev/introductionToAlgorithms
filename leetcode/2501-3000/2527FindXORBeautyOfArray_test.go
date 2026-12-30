package leetcode

import (
	"testing"
)

func TestLC2527Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, 4},
			want: 5,
		},
		{
			nums: []int{15, 45, 20, 2, 34, 35, 5, 44, 32, 30},
			want: 34,
		},
	}
	for i, test := range tests {
		got := xorBeauty(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
