package leetcode

import (
	"testing"
)

func TestLC2765Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{2, 3, 4, 3, 4},
			want: 4,
		},
		{
			nums: []int{4, 5, 6},
			want: 2,
		},
	}
	for i, test := range tests {
		got := alternatingSubarray(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
