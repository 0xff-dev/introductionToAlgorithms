package leetcode

import (
	"testing"
)

func TestLC982Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{2, 1, 3},
			want: 12,
		},
		{
			nums: []int{0, 0, 0},
			want: 27,
		},
	}
	for i, test := range tests {
		got := countTriplets982(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
