package leetcode

import (
	"testing"
)

func TestLC1509Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{5, 3, 2, 4},
			want: 0,
		},
		{
			nums: []int{1, 5, 0, 10, 14},
			want: 1,
		},
		{
			nums: []int{3, 100, 20},
			want: 0,
		},
	}
	for i, test := range tests {
		got := minDifference(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
