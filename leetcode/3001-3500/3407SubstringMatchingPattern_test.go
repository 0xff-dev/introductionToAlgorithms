package leetcode

import (
	"testing"
)

func TestLC3407Examples(t *testing.T) {
	tests := []struct {
		s    string
		p    string
		want bool
	}{
		{
			s:    "leetcode",
			p:    "ee*e",
			want: true,
		},
		{
			s:    "car",
			p:    "c*v",
			want: false,
		},
		{
			s:    "luck",
			p:    "u*",
			want: true,
		},
	}
	for i, test := range tests {
		got := hasMatch(test.s, test.p)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
