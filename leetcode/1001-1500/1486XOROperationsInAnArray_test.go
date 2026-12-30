package leetcode

import (
	"testing"
)

func TestLC1486Examples(t *testing.T) {
	tests := []struct {
		n     int
		start int
		want  int
	}{
		{
			n:     5,
			start: 0,
			want:  8,
		},
		{
			n:     4,
			start: 3,
			want:  8,
		},
	}
	for i, test := range tests {
		got := xorOperation(test.n, test.start)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
