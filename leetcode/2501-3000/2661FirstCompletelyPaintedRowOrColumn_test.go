package leetcode

import (
	"testing"
)

func TestLC2661Examples(t *testing.T) {
	tests := []struct {
		arr  []int
		mat  [][]int
		want int
	}{
		{
			arr:  []int{1, 3, 4, 2},
			mat:  [][]int{{1, 4}, {2, 3}},
			want: 2,
		},
		{
			arr:  []int{2, 8, 7, 4, 1, 3, 5, 6, 9},
			mat:  [][]int{{3, 2, 5}, {1, 4, 6}, {8, 7, 9}},
			want: 3,
		},
	}
	for i, test := range tests {
		got := firstCompleteIndex(test.arr, test.mat)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
