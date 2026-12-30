package leetcode

import (
	"testing"
)

func TestLC1420Examples(t *testing.T) {
	tests := []struct {
		n    int
		m    int
		k    int
		want int
	}{
		{
			n:    2,
			m:    3,
			k:    1,
			want: 6,
		},
		{
			n:    5,
			m:    2,
			k:    3,
			want: 0,
		},
		{
			n:    9,
			m:    1,
			k:    1,
			want: 1,
		},
	}
	for i, test := range tests {
		got := numOfArrays(test.n, test.m, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
