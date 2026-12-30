package leetcode

import (
	"testing"
)

func TestLC761Examples(t *testing.T) {
	tests := []struct {
		s    string
		want string
	}{
		{
			s:    "11011000",
			want: "11100100",
		},
		{
			s:    "10",
			want: "10",
		},
	}
	for i, test := range tests {
		got := makeLargestSpecial(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
