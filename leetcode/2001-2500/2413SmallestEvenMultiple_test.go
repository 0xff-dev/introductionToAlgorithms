package leetcode

import (
	"testing"
)

func TestLC2413Examples(t *testing.T) {
	tests := []struct {
		n    int
		want int
	}{
		{
			n:    5,
			want: 10,
		},
		{
			n:    6,
			want: 6,
		},
	}
	for i, test := range tests {
		got := smallestEvenMultiple(test.n)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
