package leetcode

import (
	"testing"
)

func TestLC1016Examples(t *testing.T) {
	tests := []struct {
		s    string
		n    int
		want bool
	}{
		{
			s:    "0110",
			n:    3,
			want: true,
		},
		{
			s:    "0110",
			n:    4,
			want: false,
		},
	}
	for i, test := range tests {
		got := queryString(test.s, test.n)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
