package leetcode

import (
	"testing"
)

func TestLC3514Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, 3},
			want: 2,
		},
		{
			nums: []int{6, 7, 8, 9},
			want: 4,
		},
	}
	for i, test := range tests {
		got := uniqueXorTriplets3514(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
