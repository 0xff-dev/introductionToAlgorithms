package leetcode

import (
	"testing"
)

func TestLC1411Examples(t *testing.T) {
	tests := []struct {
		n    int
		want int
	}{
		{
			n:    1,
			want: 12,
		},
		{
			n:    5000,
			want: 30228214,
		},
	}
	for i, test := range tests {
		got := numOfWays(test.n)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
