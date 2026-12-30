package leetcode

import (
	"testing"
)

func TestLC2760Examples(t *testing.T) {
	tests := []struct {
		nums      []int
		threshold int
		want      int
	}{
		{
			nums:      []int{3, 2, 5, 4},
			threshold: 5,
			want:      3,
		},
		{
			nums:      []int{1, 2},
			threshold: 2,
			want:      1,
		},
		{
			nums:      []int{2, 3, 4, 5},
			threshold: 4,
			want:      3,
		},
	}
	for i, test := range tests {
		got := longestAlternatingSubarray(test.nums, test.threshold)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
