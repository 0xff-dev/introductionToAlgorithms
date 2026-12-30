package leetcode

import (
	"testing"
)

func TestLC3577Examples(t *testing.T) {
	tests := []struct {
		complexity []int
		want       int
	}{
		{
			complexity: []int{1, 2, 3},
			want:       2,
		},
		{
			complexity: []int{3, 3, 3, 4, 4, 4},
			want:       0,
		},
	}
	for i, test := range tests {
		got := countPermutations(test.complexity)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
