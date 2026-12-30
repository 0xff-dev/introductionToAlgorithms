package leetcode

import (
	"testing"
)

func TestLC2606Examples(t *testing.T) {
	tests := []struct {
		s     string
		chars string
		vals  []int
		want  int
	}{
		{
			s:     "adaa",
			chars: "d",
			vals:  []int{-1000},
			want:  2,
		},
		{
			s:     "abc",
			chars: "abc",
			vals:  []int{-1, -1, -1},
			want:  0,
		},
	}
	for i, test := range tests {
		got := maximumCostSubstring(test.s, test.chars, test.vals)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
