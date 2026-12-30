package leetcode

import (
	"testing"
)

func TestLC3536Examples(t *testing.T) {
	tests := []struct {
		n    int
		want int
	}{
		{
			n:    31,
			want: 3,
		},
		{
			n:    22,
			want: 4,
		},
		{
			n:    124,
			want: 8,
		},
	}
	for i, test := range tests {
		got := maxProduct3536(test.n)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
