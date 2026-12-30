package leetcode

import (
	"testing"
)

func TestLC962Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{6, 0, 8, 2, 1, 5},
			want: 4,
		},
		{
			nums: []int{9, 8, 1, 0, 1, 9, 4, 0, 4, 1},
			want: 7,
		},
	}
	for i, test := range tests {
		got := maxWidthRamp(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
