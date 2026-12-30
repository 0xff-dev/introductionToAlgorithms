package leetcode

import (
	"testing"
)

func TestLC1283Examples(t *testing.T) {
	tests := []struct {
		nums      []int
		threshold int
		want      int
	}{
		{
			nums:      []int{1, 2, 5, 9},
			threshold: 6,
			want:      5,
		},
		{
			nums:      []int{44, 22, 33, 11, 1},
			threshold: 5,
			want:      44,
		},
	}
	for i, test := range tests {
		got := smallestDivisor(test.nums, test.threshold)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
