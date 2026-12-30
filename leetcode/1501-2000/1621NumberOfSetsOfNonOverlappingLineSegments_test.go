package leetcode

import (
	"testing"
)

func TestLC1621Examples(t *testing.T) {
	tests := []struct {
		n    int
		k    int
		want int
	}{
		{
			n:    4,
			k:    2,
			want: 5,
		},
		{
			n:    3,
			k:    1,
			want: 3,
		},
		{
			n:    30,
			k:    7,
			want: 796297179,
		},
	}
	for i, test := range tests {
		got := numberOfSets(test.n, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
