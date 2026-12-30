package leetcode

import (
	"testing"
)

func TestLC3345Examples(t *testing.T) {
	tests := []struct {
		n    int
		t    int
		want int
	}{
		{
			n:    10,
			t:    2,
			want: 10,
		},
		{
			n:    15,
			t:    3,
			want: 16,
		},
	}
	for i, test := range tests {
		got := smallestNumber3345(test.n, test.t)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
