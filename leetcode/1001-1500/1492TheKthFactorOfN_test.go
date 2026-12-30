package leetcode

import (
	"testing"
)

func TestLC1492Examples(t *testing.T) {
	tests := []struct {
		n    int
		k    int
		want int
	}{
		{
			n:    12,
			k:    3,
			want: 3,
		},
		{
			n:    7,
			k:    2,
			want: 7,
		},
		{
			n:    4,
			k:    4,
			want: -1,
		},
	}
	for i, test := range tests {
		got := kthFactor(test.n, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
