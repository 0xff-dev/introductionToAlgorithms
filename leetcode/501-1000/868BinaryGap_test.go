package leetcode

import (
	"testing"
)

func TestLC868Examples(t *testing.T) {
	tests := []struct {
		n    int
		want int
	}{
		{
			n:    22,
			want: 2,
		},
		{
			n:    8,
			want: 0,
		},
		{
			n:    5,
			want: 2,
		},
	}
	for i, test := range tests {
		got := binaryGap(test.n)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
