package leetcode

import (
	"testing"
)

func TestLC1952Examples(t *testing.T) {
	tests := []struct {
		n    int
		want bool
	}{
		{
			n:    2,
			want: false,
		},
		{
			n:    4,
			want: true,
		},
	}
	for i, test := range tests {
		got := isThree(test.n)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
