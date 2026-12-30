package leetcode

import (
	"testing"
)

func TestLC2848Examples(t *testing.T) {
	tests := []struct {
		nums [][]int
		want int
	}{
		{
			nums: [][]int{{3, 6}, {1, 5}, {4, 7}},
			want: 7,
		},
		{
			nums: [][]int{{1, 3}, {5, 8}},
			want: 7,
		},
	}
	for i, test := range tests {
		got := numberOfPoints(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
