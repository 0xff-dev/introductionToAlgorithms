package leetcode

import (
	"testing"
)

func TestLC1888Examples(t *testing.T) {
	tests := []struct {
		s    string
		want int
	}{
		{
			s:    "111000",
			want: 2,
		},
		{
			s:    "010",
			want: 0,
		},
		{
			s:    "1110",
			want: 1,
		},
	}
	for i, test := range tests {
		got := minFlips1888(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
