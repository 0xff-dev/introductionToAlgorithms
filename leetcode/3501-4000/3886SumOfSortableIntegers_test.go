package leetcode

import (
	"testing"
)

func TestLC3886Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{3, 1, 2},
			want: 3,
		},
		{
			nums: []int{7, 6, 5},
			want: 0,
		},
		{
			nums: []int{5, 8},
			want: 3,
		},
	}
	for i, test := range tests {
		got := sortableIntegers(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
