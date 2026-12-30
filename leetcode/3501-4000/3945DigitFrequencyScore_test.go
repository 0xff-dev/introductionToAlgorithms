package leetcode

import (
	"testing"
)

func TestLC3945Examples(t *testing.T) {
	tests := []struct {
		n    int
		want int
	}{
		{
			n:    122,
			want: 5,
		},
		{
			n:    101,
			want: 2,
		},
	}
	for i, test := range tests {
		got := digitFrequencyScore(test.n)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
