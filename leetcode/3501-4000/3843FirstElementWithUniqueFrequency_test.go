package leetcode

import (
	"testing"
)

func TestLC3843Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{20, 10, 30, 30},
			want: 30,
		},
		{
			nums: []int{20, 20, 10, 30, 30, 30},
			want: 20,
		},
		{
			nums: []int{10, 10, 20, 20},
			want: -1,
		},
	}
	for i, test := range tests {
		got := firstUniqueFreq(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
