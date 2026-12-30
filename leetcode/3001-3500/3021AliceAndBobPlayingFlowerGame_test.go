package leetcode

import (
	"testing"
)

func TestLC3021Examples(t *testing.T) {
	tests := []struct {
		n    int
		m    int
		want int64
	}{
		{
			n:    3,
			m:    2,
			want: 3,
		},
		{
			n:    1,
			m:    1,
			want: 0,
		},
	}
	for i, test := range tests {
		got := flowerGame(test.n, test.m)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
