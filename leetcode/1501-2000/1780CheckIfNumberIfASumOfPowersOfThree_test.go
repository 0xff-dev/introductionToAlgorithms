package leetcode

import (
	"testing"
)

func TestLC1780Examples(t *testing.T) {
	tests := []struct {
		n    int
		want bool
	}{
		{
			n:    12,
			want: true,
		},
		{
			n:    91,
			want: true,
		},
		{
			n:    21,
			want: false,
		},
	}
	for i, test := range tests {
		got := checkPowersOfThree(test.n)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
