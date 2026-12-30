package leetcode

import (
	"testing"
)

func TestLC1679Examples(t *testing.T) {
	tests := []struct {
		nums []int
		k    int
		want int
	}{
		{
			nums: []int{1, 2, 3, 4},
			k:    5,
			want: 2,
		},
		{
			nums: []int{3, 1, 3, 4, 3},
			k:    6,
			want: 1,
		},
	}
	for i, test := range tests {
		got := maxOperations(test.nums, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
