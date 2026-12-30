package leetcode

import (
	"testing"
)

func TestLC3411Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, 2, 1, 2, 1, 1, 1},
			want: 5,
		},
		{
			nums: []int{2, 3, 4, 5, 6},
			want: 3,
		},
		{
			nums: []int{1, 2, 3, 1, 4, 5, 1},
			want: 5,
		},
	}
	for i, test := range tests {
		got := maxLength(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
