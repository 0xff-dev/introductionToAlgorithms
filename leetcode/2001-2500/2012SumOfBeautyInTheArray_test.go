package leetcode

import (
	"testing"
)

func TestLC2012Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, 2, 3},
			want: 2,
		},
		{
			nums: []int{2, 4, 6, 4},
			want: 1,
		},
		{
			nums: []int{3, 2, 1},
			want: 0,
		},
	}
	for i, test := range tests {
		got := sumOfBeauties(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
