package leetcode

import (
	"testing"
)

func TestLC3034Examples(t *testing.T) {
	tests := []struct {
		nums    []int
		pattern []int
		want    int
	}{
		{
			nums:    []int{1, 2, 3, 4, 5, 6},
			pattern: []int{1, 1},
			want:    4,
		},
		{
			nums:    []int{1, 4, 4, 1, 3, 5, 5, 3},
			pattern: []int{1, 0, -1},
			want:    2,
		},
	}
	for i, test := range tests {
		got := countMatchingSubarrays(test.nums, test.pattern)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
