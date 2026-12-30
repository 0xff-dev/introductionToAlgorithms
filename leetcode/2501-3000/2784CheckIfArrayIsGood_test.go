package leetcode

import (
	"testing"
)

func TestLC2784Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want bool
	}{
		{
			nums: []int{2, 1, 3},
			want: false,
		},
		{
			nums: []int{1, 3, 3, 2},
			want: true,
		},
		{
			nums: []int{1, 1},
			want: true,
		},
		{
			nums: []int{3, 4, 4, 1, 2, 1},
			want: false,
		},
	}
	for i, test := range tests {
		got := isGood(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
