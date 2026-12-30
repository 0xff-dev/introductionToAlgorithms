package leetcode

import (
	"testing"
)

func TestLC2434Examples(t *testing.T) {
	tests := []struct {
		s    string
		want string
	}{
		{
			s:    "zza",
			want: "azz",
		},
		{
			s:    "bac",
			want: "abc",
		},
		{
			s:    "bdda",
			want: "addb",
		},
	}
	for i, test := range tests {
		got := robotWithString(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
