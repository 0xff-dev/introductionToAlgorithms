package leetcode

import (
	"testing"
)

func TestLC3020Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{5, 4, 1, 2, 2},
			want: 3,
		},
		{
			nums: []int{1, 3, 2, 4},
			want: 1,
		},
	}
	for i, test := range tests {
		got := maximumLength3020(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
