package leetcode

import (
	"testing"
)

func TestLC3300Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{10, 12, 13, 14},
			want: 1,
		},
		{
			nums: []int{1, 2, 3, 4},
			want: 1,
		},
		{
			nums: []int{999, 19, 199},
			want: 10,
		},
	}
	for i, test := range tests {
		got := minElement(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
