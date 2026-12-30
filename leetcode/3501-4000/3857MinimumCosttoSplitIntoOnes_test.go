package leetcode

import (
	"testing"
)

func TestLC3857Examples(t *testing.T) {
	tests := []struct {
		n    int
		want int
	}{
		{
			n:    3,
			want: 3,
		},
		{
			n:    4,
			want: 6,
		},
	}
	for i, test := range tests {
		got := minCost3857(test.n)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
