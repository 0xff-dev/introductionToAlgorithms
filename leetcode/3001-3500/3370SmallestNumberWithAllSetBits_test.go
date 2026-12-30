package leetcode

import (
	"testing"
)

func TestLC3370Examples(t *testing.T) {
	tests := []struct {
		n    int
		want int
	}{
		{
			n:    5,
			want: 7,
		},
		{
			n:    10,
			want: 15,
		},
		{
			n:    3,
			want: 3,
		},
	}
	for i, test := range tests {
		got := smallestNumber3370(test.n)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
