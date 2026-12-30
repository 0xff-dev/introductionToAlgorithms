package leetcode

import (
	"testing"
)

func TestLC3658Examples(t *testing.T) {
	tests := []struct {
		n    int
		want int
	}{
		{
			n:    4,
			want: 4,
		},
		{
			n:    5,
			want: 5,
		},
	}
	for i, test := range tests {
		got := gcdOfOddEvenSums(test.n)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
