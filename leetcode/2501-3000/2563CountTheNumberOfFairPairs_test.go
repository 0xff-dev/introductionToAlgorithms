package leetcode

import (
	"testing"
)

func TestLC2563Examples(t *testing.T) {
	tests := []struct {
		nums  []int
		lower int
		upper int
		want  int64
	}{
		{
			nums:  []int{0, 1, 7, 4, 4, 5},
			lower: 3,
			upper: 6,
			want:  6,
		},
		{
			nums:  []int{1, 7, 9, 2, 5},
			lower: 11,
			upper: 11,
			want:  1,
		},
	}
	for i, test := range tests {
		got := countFairPairs(test.nums, test.lower, test.upper)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
