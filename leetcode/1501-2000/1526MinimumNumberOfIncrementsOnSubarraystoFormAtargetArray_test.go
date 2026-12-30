package leetcode

import (
	"testing"
)

func TestLC1526Examples(t *testing.T) {
	tests := []struct {
		target []int
		want   int
	}{
		{
			target: []int{1, 2, 3, 2, 1},
			want:   3,
		},
		{
			target: []int{3, 1, 1, 2},
			want:   4,
		},
		{
			target: []int{3, 1, 5, 4, 2},
			want:   7,
		},
	}
	for i, test := range tests {
		got := minNumberOperations(test.target)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
