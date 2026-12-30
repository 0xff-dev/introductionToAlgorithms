package leetcode

import (
	"testing"
)

func TestLC2894Examples(t *testing.T) {
	tests := []struct {
		n    int
		m    int
		want int
	}{
		{
			n:    10,
			m:    3,
			want: 19,
		},
		{
			n:    5,
			m:    6,
			want: 15,
		},
		{
			n:    5,
			m:    1,
			want: -15,
		},
	}
	for i, test := range tests {
		got := differenceOfSums(test.n, test.m)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
