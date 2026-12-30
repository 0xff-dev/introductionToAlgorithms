package leetcode

import (
	"testing"
)

func TestLC2929Examples(t *testing.T) {
	tests := []struct {
		n     int
		limit int
		want  int64
	}{
		{
			n:     5,
			limit: 2,
			want:  3,
		},
		{
			n:     3,
			limit: 3,
			want:  10,
		},
	}
	for i, test := range tests {
		got := distributeCandies2929(test.n, test.limit)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
