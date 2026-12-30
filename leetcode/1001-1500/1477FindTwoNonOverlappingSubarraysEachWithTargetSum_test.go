package leetcode

import (
	"testing"
)

func TestLC1477Examples(t *testing.T) {
	tests := []struct {
		arr    []int
		target int
		want   int
	}{
		{
			arr:    []int{3, 2, 2, 4, 3},
			target: 3,
			want:   2,
		},
		{
			arr:    []int{7, 3, 4, 7},
			target: 7,
			want:   2,
		},
		{
			arr:    []int{4, 3, 2, 6, 2, 3, 4},
			target: 6,
			want:   -1,
		},
	}
	for i, test := range tests {
		got := minSumOfLengths(test.arr, test.target)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
