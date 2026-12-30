package leetcode

import (
	"testing"
)

func TestLC3347Examples(t *testing.T) {
	tests := []struct {
		nums          []int
		k             int
		numOperations int
		want          int
	}{
		{
			nums:          []int{1, 4, 5},
			k:             1,
			numOperations: 2,
			want:          2,
		},
		{
			nums:          []int{5, 11, 20, 20},
			k:             5,
			numOperations: 1,
			want:          2,
		},
	}
	for i, test := range tests {
		got := maxFrequency3347(test.nums, test.k, test.numOperations)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
