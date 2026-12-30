package leetcode

import (
	"testing"
)

func TestLC551Examples(t *testing.T) {
	tests := []struct {
		s    string
		want bool
	}{
		{
			s:    "PPALLP",
			want: true,
		},
		{
			s:    "PPALLL",
			want: false,
		},
	}
	for i, test := range tests {
		got := checkRecord551(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
