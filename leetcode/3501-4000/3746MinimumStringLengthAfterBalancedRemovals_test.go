package leetcode

import (
	"testing"
)

func TestLC3746Examples(t *testing.T) {
	tests := []struct {
		s    string
		want int
	}{
		{
			s:    "aabbab",
			want: 0,
		},
		{
			s:    "aaaa",
			want: 4,
		},
		{
			s:    "aaabb",
			want: 1,
		},
	}
	for i, test := range tests {
		got := minLengthAfterRemovals(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
