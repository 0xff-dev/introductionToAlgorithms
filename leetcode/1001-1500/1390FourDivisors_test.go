package leetcode

import (
	"testing"
)

func TestLC1390Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{21, 4, 7},
			want: 32,
		},
		{
			nums: []int{21, 21},
			want: 64,
		},
		{
			nums: []int{1, 2, 3, 4, 5},
			want: 0,
		},
	}
	for i, test := range tests {
		got := sumFourDivisors(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
