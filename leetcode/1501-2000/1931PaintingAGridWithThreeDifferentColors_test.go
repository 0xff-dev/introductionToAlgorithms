package leetcode

import (
	"testing"
)

func TestLC1931Examples(t *testing.T) {
	tests := []struct {
		m    int
		n    int
		want int
	}{
		{
			m:    1,
			n:    1,
			want: 3,
		},
		{
			m:    1,
			n:    2,
			want: 6,
		},
		{
			m:    5,
			n:    5,
			want: 580986,
		},
	}
	for i, test := range tests {
		got := colorTheGrid(test.m, test.n)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
