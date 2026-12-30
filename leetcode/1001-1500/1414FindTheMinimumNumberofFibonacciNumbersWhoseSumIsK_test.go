package leetcode

import (
	"testing"
)

func TestLC1414Examples(t *testing.T) {
	tests := []struct {
		k    int
		want int
	}{
		{
			k:    7,
			want: 2,
		},
		{
			k:    10,
			want: 2,
		},
		{
			k:    19,
			want: 3,
		},
	}
	for i, test := range tests {
		got := findMinFibonacciNumbers(test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
