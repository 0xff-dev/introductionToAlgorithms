package leetcode

import (
	"testing"
)

func TestLC2081Examples(t *testing.T) {
	tests := []struct {
		k    int
		n    int
		want int64
	}{
		{
			k:    2,
			n:    5,
			want: 25,
		},
		{
			k:    3,
			n:    7,
			want: 499,
		},
		{
			k:    7,
			n:    17,
			want: 20379000,
		},
	}
	for i, test := range tests {
		got := kMirror(test.k, test.n)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
