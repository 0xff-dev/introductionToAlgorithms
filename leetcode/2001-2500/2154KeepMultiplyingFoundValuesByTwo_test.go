package leetcode

import (
	"testing"
)

func TestLC2154Examples(t *testing.T) {
	tests := []struct {
		nums     []int
		original int
		want     int
	}{
		{
			nums:     []int{5, 3, 6, 1, 12},
			original: 3,
			want:     24,
		},
		{
			nums:     []int{2, 7, 9},
			original: 4,
			want:     4,
		},
	}
	for i, test := range tests {
		got := findFinalValue(test.nums, test.original)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
