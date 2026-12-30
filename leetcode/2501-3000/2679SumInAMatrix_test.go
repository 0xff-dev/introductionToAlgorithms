package leetcode

import (
	"testing"
)

func TestLC2679Examples(t *testing.T) {
	tests := []struct {
		nums [][]int
		want int
	}{
		{
			nums: [][]int{{7, 2, 1}, {6, 4, 2}, {6, 5, 3}, {3, 2, 1}},
			want: 15,
		},
		{
			nums: [][]int{{1}},
			want: 1,
		},
	}
	for i, test := range tests {
		got := matrixSum2679(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
