package leetcode

import (
	"testing"
)

func TestLC1525Examples(t *testing.T) {
	tests := []struct {
		s    string
		want int
	}{
		{
			s:    "aacaba",
			want: 2,
		},
		{
			s:    "abcd",
			want: 1,
		},
	}
	for i, test := range tests {
		got := numSplits(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
