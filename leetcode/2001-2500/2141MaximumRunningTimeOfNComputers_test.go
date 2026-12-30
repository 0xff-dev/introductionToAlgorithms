package leetcode

import (
	"testing"
)

func TestLC2141Examples(t *testing.T) {
	tests := []struct {
		n         int
		batteries []int
		want      int64
	}{
		{
			n:         2,
			batteries: []int{3, 3, 3},
			want:      4,
		},
		{
			n:         2,
			batteries: []int{1, 1, 1, 1},
			want:      2,
		},
	}
	for i, test := range tests {
		got := maxRunTime(test.n, test.batteries)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
