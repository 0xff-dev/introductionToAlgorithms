package leetcode

import (
	"testing"
)

func TestLC1806Examples(t *testing.T) {
	tests := []struct {
		n    int
		want int
	}{
		{
			n:    2,
			want: 1,
		},
		{
			n:    4,
			want: 2,
		},
		{
			n:    6,
			want: 4,
		},
	}
	for i, test := range tests {
		got := reinitializePermutation(test.n)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
