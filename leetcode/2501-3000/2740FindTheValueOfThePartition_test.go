package leetcode

import (
	"testing"
)

func TestLC2740Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, 3, 2, 4},
			want: 1,
		},
		{
			nums: []int{100, 1, 10},
			want: 9,
		},
	}
	for i, test := range tests {
		got := findValueOfPartition(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
