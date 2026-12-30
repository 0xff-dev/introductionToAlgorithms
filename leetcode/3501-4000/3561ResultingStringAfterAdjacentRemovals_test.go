package leetcode

import (
	"testing"
)

func TestLC3561Examples(t *testing.T) {
	tests := []struct {
		s    string
		want string
	}{
		{
			s:    "abc",
			want: "c",
		},
		{
			s:    "adcb",
			want: "",
		},
		{
			s:    "zadb",
			want: "db",
		},
	}
	for i, test := range tests {
		got := resultingString(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
