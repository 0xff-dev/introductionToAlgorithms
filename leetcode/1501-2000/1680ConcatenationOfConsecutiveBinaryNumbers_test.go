package leetcode

import (
	"testing"
)

func TestLC1680Examples(t *testing.T) {
	tests := []struct {
		n    int
		want int
	}{
		{
			n:    1,
			want: 1,
		},
		{
			n:    3,
			want: 27,
		},
		{
			n:    12,
			want: 505379714,
		},
	}
	for i, test := range tests {
		got := concatenatedBinary(test.n)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
