package leetcode

import (
	"testing"
)

func TestLC762Examples(t *testing.T) {
	tests := []struct {
		left  int
		right int
		want  int
	}{
		{
			left:  6,
			right: 10,
			want:  4,
		},
		{
			left:  10,
			right: 15,
			want:  5,
		},
	}
	for i, test := range tests {
		got := countPrimeSetBits(test.left, test.right)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
