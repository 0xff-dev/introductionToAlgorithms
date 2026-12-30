package leetcode

import (
	"testing"
)

func TestLC1545Examples(t *testing.T) {
	tests := []struct {
		n    int
		k    int
		want byte
	}{
		{
			n:    3,
			k:    1,
			want: '0',
		},
		{
			n:    4,
			k:    11,
			want: '1',
		},
	}
	for i, test := range tests {
		got := findKthBit(test.n, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
