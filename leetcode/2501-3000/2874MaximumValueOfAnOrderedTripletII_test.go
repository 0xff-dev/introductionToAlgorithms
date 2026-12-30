package leetcode

import (
	"testing"
)

func TestLC2874Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int64
	}{
		{
			nums: []int{12, 6, 1, 2, 7},
			want: 77,
		},
		{
			nums: []int{1, 10, 3, 4, 19},
			want: 133,
		},
		{
			nums: []int{1, 2, 3},
			want: 0,
		},
	}
	for i, test := range tests {
		got := maximumTripletValue2874(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
