package leetcode

import (
	"testing"
)

func TestLC923Examples(t *testing.T) {
	tests := []struct {
		arr    []int
		target int
		want   int
	}{
		{
			arr:    []int{1, 1, 2, 2, 3, 3, 4, 4, 5, 5},
			target: 8,
			want:   20,
		},
		{
			arr:    []int{1, 1, 2, 2, 2, 2},
			target: 5,
			want:   12,
		},
		{
			arr:    []int{2, 1, 3},
			target: 6,
			want:   1,
		},
	}
	for i, test := range tests {
		got := threeSumMulti(test.arr, test.target)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
