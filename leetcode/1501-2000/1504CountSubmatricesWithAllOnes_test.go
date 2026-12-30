package leetcode

import (
	"testing"
)

func TestLC1504Examples(t *testing.T) {
	tests := []struct {
		mat  [][]int
		want int
	}{
		{
			mat:  [][]int{{1, 0, 1}, {1, 1, 0}, {1, 1, 0}},
			want: 13,
		},
		{
			mat:  [][]int{{0, 1, 1, 0}, {0, 1, 1, 1}, {1, 1, 1, 0}},
			want: 24,
		},
	}
	for i, test := range tests {
		got := numSubmat(test.mat)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
