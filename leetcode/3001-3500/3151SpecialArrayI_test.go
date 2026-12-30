package leetcode

import (
	"testing"
)

func TestLC3151Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want bool
	}{
		{
			nums: []int{1},
			want: true,
		},
		{
			nums: []int{2, 1, 4},
			want: true,
		},
		{
			nums: []int{4, 3, 1, 6},
			want: false,
		},
	}
	for i, test := range tests {
		got := isArraySpecial3151(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
