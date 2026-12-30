package leetcode

import (
	"testing"
)

func TestLC541Examples(t *testing.T) {
	tests := []struct {
		s    string
		k    int
		want string
	}{
		{
			s:    "abcdefg",
			k:    2,
			want: "bacdfeg",
		},
		{
			s:    "abcd",
			k:    2,
			want: "bacd",
		},
	}
	for i, test := range tests {
		got := reverseStr(test.s, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
