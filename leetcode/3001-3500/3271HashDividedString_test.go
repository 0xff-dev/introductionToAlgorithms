package leetcode

import (
	"testing"
)

func TestLC3271Examples(t *testing.T) {
	tests := []struct {
		s    string
		k    int
		want string
	}{
		{
			s:    "abcd",
			k:    2,
			want: "bf",
		},
		{
			s:    "mxz",
			k:    3,
			want: "i",
		},
	}
	for i, test := range tests {
		got := stringHash(test.s, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
