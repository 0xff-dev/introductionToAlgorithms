package leetcode

import (
	"testing"
)

func TestLC2366Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int64
	}{
		{
			nums: []int{3, 9, 3},
			want: 2,
		},
		{
			nums: []int{1, 2, 3, 4, 5},
			want: 0,
		},
	}
	for i, test := range tests {
		got := minimumReplacement(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
