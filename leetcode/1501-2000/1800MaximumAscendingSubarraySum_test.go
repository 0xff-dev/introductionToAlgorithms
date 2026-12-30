package leetcode

import (
	"testing"
)

func TestLC1800Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{10, 20, 30, 5, 10, 50},
			want: 65,
		},
		{
			nums: []int{10, 20, 30, 40, 50},
			want: 150,
		},
		{
			nums: []int{12, 17, 15, 13, 10, 11, 12},
			want: 33,
		},
	}
	for i, test := range tests {
		got := maxAscendingSum(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
