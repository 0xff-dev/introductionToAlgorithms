package leetcode

import (
	"testing"
)

func TestLC1015Examples(t *testing.T) {
	tests := []struct {
		k    int
		want int
	}{
		{
			k:    1,
			want: 1,
		},
		{
			k:    2,
			want: -1,
		},
		{
			k:    3,
			want: 3,
		},
	}
	for i, test := range tests {
		got := smallestRepunitDivByK(test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
