package leetcode

import (
	"testing"
)

func TestLC3622Examples(t *testing.T) {
	tests := []struct {
		n    int
		want bool
	}{
		{
			n:    99,
			want: true,
		},
		{
			n:    23,
			want: false,
		},
	}
	for i, test := range tests {
		got := checkDivisibility(test.n)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
