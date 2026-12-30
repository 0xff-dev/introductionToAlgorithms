package leetcode

import (
	"testing"
)

func TestLC1745Examples(t *testing.T) {
	tests := []struct {
		s    string
		want bool
	}{
		{
			s:    "abcbdd",
			want: true,
		},
		{
			s:    "bcbddxy",
			want: false,
		},
	}
	for i, test := range tests {
		got := checkPartitioning(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
