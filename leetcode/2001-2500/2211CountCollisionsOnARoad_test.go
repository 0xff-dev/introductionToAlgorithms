package leetcode

import (
	"testing"
)

func TestLC2211Examples(t *testing.T) {
	tests := []struct {
		directions string
		want       int
	}{
		{
			directions: "RLRSLL",
			want:       5,
		},
		{
			directions: "LLRR",
			want:       0,
		},
	}
	for i, test := range tests {
		got := countCollisions(test.directions)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
