package leetcode

import (
	"testing"
)

func TestLC3234Examples(t *testing.T) {
	tests := []struct {
		s    string
		want int
	}{
		{
			s:    "00011",
			want: 5,
		},
		{
			s:    "101101",
			want: 16,
		},
	}
	for i, test := range tests {
		got := numberOfSubstrings3234(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
