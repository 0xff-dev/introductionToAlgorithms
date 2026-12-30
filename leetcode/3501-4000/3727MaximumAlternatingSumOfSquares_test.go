package leetcode

import (
	"testing"
)

func TestLC3727Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int64
	}{
		{
			nums: []int{1, 2, 3},
			want: 12,
		},
		{
			nums: []int{1, -1, 2, -2, 3, -3},
			want: 16,
		},
	}
	for i, test := range tests {
		got := maxAlternatingSum3727(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
