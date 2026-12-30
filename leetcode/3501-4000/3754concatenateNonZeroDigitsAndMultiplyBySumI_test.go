package leetcode

import (
	"testing"
)

func TestLC3754Examples(t *testing.T) {
	tests := []struct {
		n    int
		want int64
	}{
		{
			n:    10203004,
			want: 12340,
		},
		{
			n:    1000,
			want: 1,
		},
	}
	for i, test := range tests {
		got := sumAndMultiply(test.n)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
