package leetcode

import (
	"testing"
)

func TestLC693Examples(t *testing.T) {
	tests := []struct {
		n    int
		want bool
	}{
		{
			n:    5,
			want: true,
		},
		{
			n:    7,
			want: false,
		},
		{
			n:    11,
			want: false,
		},
	}
	for i, test := range tests {
		got := hasAlternatingBits(test.n)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
