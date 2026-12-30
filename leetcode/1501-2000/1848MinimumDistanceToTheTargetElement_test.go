package leetcode

import (
	"testing"
)

func TestLC1848Examples(t *testing.T) {
	tests := []struct {
		nums   []int
		target int
		start  int
		want   int
	}{
		{
			nums:   []int{1, 2, 3, 4, 5},
			target: 5,
			start:  3,
			want:   1,
		},
		{
			nums:   []int{1},
			target: 1,
			start:  0,
			want:   0,
		},
		{
			nums:   []int{1, 1, 1, 1, 1, 1, 1, 1, 1, 1},
			target: 1,
			start:  0,
			want:   0,
		},
	}
	for i, test := range tests {
		got := getMinDistance(test.nums, test.target, test.start)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
