package leetcode

import (
	"testing"
)

func TestLC3174Examples(t *testing.T) {
	tests := []struct {
		s    string
		want string
	}{
		{
			s:    "abc",
			want: "abc",
		},
		{
			s:    "cb34",
			want: "",
		},
	}
	for i, test := range tests {
		got := clearDigits(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
