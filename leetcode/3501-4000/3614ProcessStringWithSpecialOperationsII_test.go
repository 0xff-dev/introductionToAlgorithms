package leetcode

import (
	"testing"
)

func TestLC3614Examples(t *testing.T) {
	tests := []struct {
		s    string
		k    int64
		want byte
	}{
		{
			s:    "a#b%*",
			k:    1,
			want: 'a',
		},
		{
			s:    "cd%#*#",
			k:    3,
			want: 'd',
		},
		{
			s:    "z*#",
			k:    0,
			want: '.',
		},
	}
	for i, test := range tests {
		got := processStr3614(test.s, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
