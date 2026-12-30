package leetcode

import (
	"testing"
)

func TestLC1439Examples(t *testing.T) {
	tests := []struct {
		mat  [][]int
		k    int
		want int
	}{
		{
			mat:  [][]int{{1, 3, 11}, {2, 4, 6}},
			k:    5,
			want: 7,
		},
		{
			mat:  [][]int{{1, 3, 11}, {2, 4, 6}},
			k:    9,
			want: 17,
		},
		{
			mat:  [][]int{{1, 10, 10}, {1, 4, 5}, {2, 3, 6}},
			k:    7,
			want: 9,
		},
	}
	for i, test := range tests {
		got := kthSmallest1439(test.mat, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
