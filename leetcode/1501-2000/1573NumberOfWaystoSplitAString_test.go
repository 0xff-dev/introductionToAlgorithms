package leetcode

import (
	"testing"
)

func TestLC1573Examples(t *testing.T) {
	tests := []struct {
		s    string
		want int
	}{
		{
			s:    "10101",
			want: 4,
		},
		{
			s:    "1001",
			want: 0,
		},
		{
			s:    "0000",
			want: 3,
		},
	}
	for i, test := range tests {
		got := numWays1573(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
