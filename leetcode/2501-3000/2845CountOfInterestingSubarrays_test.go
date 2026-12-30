package leetcode

import (
	"testing"
)

func TestLC2845Examples(t *testing.T) {
	tests := []struct {
		nums   []int
		modulo int
		k      int
		want   int64
	}{
		{
			nums:   []int{3, 2, 4},
			modulo: 2,
			k:      1,
			want:   3,
		},
		{
			nums:   []int{3, 1, 9, 6},
			modulo: 3,
			k:      0,
			want:   2,
		},
	}
	for i, test := range tests {
		got := countInterestingSubarrays(test.nums, test.modulo, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
