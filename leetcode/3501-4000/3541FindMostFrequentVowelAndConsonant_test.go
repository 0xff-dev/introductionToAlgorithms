package leetcode

import (
	"testing"
)

func TestLC3541Examples(t *testing.T) {
	tests := []struct {
		s    string
		want int
	}{
		{
			s:    "successes",
			want: 6,
		},
		{
			s:    "aeiaeia",
			want: 3,
		},
	}
	for i, test := range tests {
		got := maxFreqSum(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
