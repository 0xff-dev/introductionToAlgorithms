package leetcode

import (
	"testing"
)

func TestLC3513Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, 2},
			want: 2,
		},
		{
			nums: []int{3, 1, 2},
			want: 4,
		},
	}
	for i, test := range tests {
		got := uniqueXorTriplets(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
