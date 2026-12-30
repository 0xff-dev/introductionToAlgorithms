package leetcode

import (
	"testing"
)

func TestLC775Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want bool
	}{
		{
			nums: []int{1, 0, 2},
			want: true,
		},
		{
			nums: []int{1, 2, 0},
			want: false,
		},
	}
	for i, test := range tests {
		got := isIdealPermutation(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
