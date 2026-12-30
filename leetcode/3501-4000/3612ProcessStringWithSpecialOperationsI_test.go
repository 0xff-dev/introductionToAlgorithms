package leetcode

import (
	"testing"
)

func TestLC3612Examples(t *testing.T) {
	tests := []struct {
		s    string
		want string
	}{
		{
			s:    "a#b%*",
			want: "ba",
		},
		{
			s:    "z*#",
			want: "",
		},
	}
	for i, test := range tests {
		got := processStr(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
