package leetcode

import (
	"testing"
)

func TestLC1802Examples(t *testing.T) {
	tests := []struct {
		n      int
		index  int
		maxSum int
		want   int
	}{
		{
			n:      4,
			index:  2,
			maxSum: 6,
			want:   2,
		},
		{
			n:      6,
			index:  1,
			maxSum: 10,
			want:   3,
		},
	}
	for i, test := range tests {
		got := maxValue(test.n, test.index, test.maxSum)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
