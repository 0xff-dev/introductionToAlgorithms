package leetcode

import (
	"testing"
)

func TestLC2220Examples(t *testing.T) {
	tests := []struct {
		start int
		goal  int
		want  int
	}{
		{
			start: 10,
			goal:  7,
			want:  3,
		},
		{
			start: 3,
			goal:  4,
			want:  3,
		},
	}
	for i, test := range tests {
		got := minBitFlips(test.start, test.goal)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
