package leetcode

import (
	"testing"
)

func TestLC1884Examples(t *testing.T) {
	tests := []struct {
		n    int
		want int
	}{
		{
			n:    2,
			want: 2,
		},
		{
			n:    100,
			want: 14,
		},
	}
	for i, test := range tests {
		got := twoEggDrop(test.n)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
