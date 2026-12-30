package leetcode

import (
	"testing"
)

func TestLC848Examples(t *testing.T) {
	tests := []struct {
		s      string
		shifts []int
		want   string
	}{
		{
			s:      "abc",
			shifts: []int{3, 5, 9},
			want:   "rpl",
		},
		{
			s:      "aaa",
			shifts: []int{1, 2, 3},
			want:   "gfd",
		},
	}
	for i, test := range tests {
		got := shiftingLetters848(test.s, test.shifts)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
