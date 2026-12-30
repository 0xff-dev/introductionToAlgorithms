package leetcode

import (
	"testing"
)

func TestLC3272Examples(t *testing.T) {
	tests := []struct {
		n    int
		k    int
		want int64
	}{
		{
			n:    3,
			k:    5,
			want: 27,
		},
		{
			n:    1,
			k:    4,
			want: 2,
		},
		{
			n:    5,
			k:    6,
			want: 2468,
		},
	}
	for i, test := range tests {
		got := countGoodIntegers(test.n, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
