package leetcode

import (
	"testing"
)

func TestLC2571Examples(t *testing.T) {
	tests := []struct {
		n    int
		want int
	}{
		{
			n:    39,
			want: 3,
		},
		{
			n:    54,
			want: 3,
		},
	}
	for i, test := range tests {
		got := minOperations2571(test.n)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
