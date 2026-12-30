package leetcode

import (
	"testing"
)

func TestLC1726Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{2, 3, 4, 6},
			want: 8,
		},
		{
			nums: []int{1, 2, 4, 5, 10},
			want: 16,
		},
	}
	for i, test := range tests {
		got := tupleSameProduct(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
