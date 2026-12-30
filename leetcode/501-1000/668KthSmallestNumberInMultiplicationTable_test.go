package leetcode

import (
	"testing"
)

func TestLC668Examples(t *testing.T) {
	tests := []struct {
		m    int
		n    int
		k    int
		want int
	}{
		{
			m:    3,
			n:    3,
			k:    5,
			want: 3,
		},
		{
			m:    2,
			n:    3,
			k:    6,
			want: 6,
		},
	}
	for i, test := range tests {
		got := findKthNumber668(test.m, test.n, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
