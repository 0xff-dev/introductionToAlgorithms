package leetcode

import (
	"testing"
)

func TestLC2275Examples(t *testing.T) {
	tests := []struct {
		candidates []int
		want       int
	}{
		{
			candidates: []int{16, 17, 71, 62, 12, 24, 14},
			want:       4,
		},
		{
			candidates: []int{8, 8},
			want:       2,
		},
	}
	for i, test := range tests {
		got := largestCombination(test.candidates)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
