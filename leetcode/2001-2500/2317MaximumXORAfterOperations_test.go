package leetcode

import (
	"testing"
)

func TestLC2317Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{3, 2, 4, 6},
			want: 7,
		},
		{
			nums: []int{1, 2, 3, 9, 2},
			want: 11,
		},
	}
	for i, test := range tests {
		got := maximumXOR(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
