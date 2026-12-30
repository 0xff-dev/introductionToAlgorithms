package leetcode

import (
	"testing"
)

func TestLC2652Examples(t *testing.T) {
	tests := []struct {
		n    int
		want int
	}{
		{
			n:    7,
			want: 21,
		},
		{
			n:    10,
			want: 40,
		},
		{
			n:    9,
			want: 30,
		},
	}
	for i, test := range tests {
		got := sumOfMultiples(test.n)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
