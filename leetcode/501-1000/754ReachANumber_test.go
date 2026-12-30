package leetcode

import (
	"testing"
)

func TestLC754Examples(t *testing.T) {
	tests := []struct {
		target int
		want   int
	}{
		{
			target: 2,
			want:   3,
		},
		{
			target: 3,
			want:   2,
		},
	}
	for i, test := range tests {
		got := reachNumber(test.target)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
