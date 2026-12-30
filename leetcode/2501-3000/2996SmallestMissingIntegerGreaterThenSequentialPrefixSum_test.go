package leetcode

import (
	"testing"
)

func TestLC2996Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, 2, 3, 2, 5},
			want: 6,
		},
		{
			nums: []int{3, 4, 5, 1, 12, 14, 13},
			want: 15,
		},
	}
	for i, test := range tests {
		got := missingInteger(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
