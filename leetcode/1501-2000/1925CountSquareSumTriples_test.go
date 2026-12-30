package leetcode

import (
	"testing"
)

func TestLC1925Examples(t *testing.T) {
	tests := []struct {
		n    int
		want int
	}{
		{
			n:    5,
			want: 2,
		},
		{
			n:    10,
			want: 4,
		},
	}
	for i, test := range tests {
		got := countTriples(test.n)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
