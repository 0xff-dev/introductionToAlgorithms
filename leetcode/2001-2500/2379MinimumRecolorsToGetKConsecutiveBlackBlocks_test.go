package leetcode

import (
	"testing"
)

func TestLC2379Examples(t *testing.T) {
	tests := []struct {
		blocks string
		k      int
		want   int
	}{
		{
			blocks: "WBBWWBBWBW",
			k:      7,
			want:   3,
		},
		{
			blocks: "WBWBBBW",
			k:      2,
			want:   0,
		},
	}
	for i, test := range tests {
		got := minimumRecolors(test.blocks, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
