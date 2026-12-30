package leetcode

import (
	"testing"
)

func TestLC3918Examples(t *testing.T) {
	tests := []struct {
		n    int
		want int
	}{
		{
			n:    13,
			want: 132,
		},
		{
			n:    10,
			want: 17,
		},
		{
			n:    8,
			want: 0,
		},
	}
	for i, test := range tests {
		got := sumOfPrimesInRange(test.n)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
