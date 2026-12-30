package leetcode

import (
	"testing"
)

func TestLC2833Examples(t *testing.T) {
	tests := []struct {
		moves string
		want  int
	}{
		{
			moves: "L_RL__R",
			want:  3,
		},
		{
			moves: "_R__LL_",
			want:  5,
		},
		{
			moves: "_______",
			want:  7,
		},
	}
	for i, test := range tests {
		got := furthestDistanceFromOrigin(test.moves)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
