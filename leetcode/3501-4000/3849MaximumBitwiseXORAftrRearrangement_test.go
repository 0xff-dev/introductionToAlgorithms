package leetcode

import (
	"testing"
)

func TestLC3849Examples(t *testing.T) {
	tests := []struct {
		s    string
		t    string
		want string
	}{
		{
			s:    "101",
			t:    "011",
			want: "110",
		},
		{
			s:    "0110",
			t:    "1110",
			want: "1101",
		},
		{
			s:    "0101",
			t:    "1001",
			want: "1111",
		},
	}
	for i, test := range tests {
		got := maximumXor(test.s, test.t)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
