package leetcode

import (
	"testing"
)

func TestLC2381Examples(t *testing.T) {
	tests := []struct {
		str    string
		shifts [][]int
		want   string
	}{
		{
			str:    "abc",
			shifts: [][]int{{0, 1, 0}, {1, 2, 1}, {0, 2, 1}},
			want:   "ace",
		},
		{
			str:    "dztz",
			shifts: [][]int{{0, 0, 0}, {1, 1, 1}},
			want:   "catz",
		},
	}
	for i, test := range tests {
		got := shiftingLetters(test.str, test.shifts)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
