package leetcode

import (
	"testing"
)

func TestLC961Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, 2, 3, 3},
			want: 3,
		},
		{
			nums: []int{2, 1, 2, 5, 3, 2},
			want: 2,
		},
		{
			nums: []int{5, 1, 5, 2, 5, 3, 5, 4},
			want: 5,
		},
	}
	for i, test := range tests {
		got := repeatedNTimes(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
