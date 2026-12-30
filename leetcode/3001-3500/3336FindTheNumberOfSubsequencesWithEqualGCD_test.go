package leetcode

import (
	"testing"
)

func TestLC3336Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, 2, 3, 4},
			want: 10,
		},
		{
			nums: []int{10, 20, 30},
			want: 2,
		},
		{
			nums: []int{1, 1, 1, 1},
			want: 50,
		},
	}
	for i, test := range tests {
		got := subsequencePairCount(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
