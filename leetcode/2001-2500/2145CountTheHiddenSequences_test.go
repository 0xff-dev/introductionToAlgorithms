package leetcode

import (
	"testing"
)

func TestLC2145Examples(t *testing.T) {
	tests := []struct {
		differences []int
		lower       int
		upper       int
		want        int
	}{
		{
			differences: []int{1, -3, 4},
			lower:       1,
			upper:       6,
			want:        2,
		},
		{
			differences: []int{3, -4, 5, 1, -2},
			lower:       -4,
			upper:       5,
			want:        4,
		},
		{
			differences: []int{4, -7, 2},
			lower:       3,
			upper:       6,
			want:        0,
		},
	}
	for i, test := range tests {
		got := numberOfArrays2145(test.differences, test.lower, test.upper)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
