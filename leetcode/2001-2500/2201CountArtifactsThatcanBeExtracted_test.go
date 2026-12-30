package leetcode

import (
	"testing"
)

func TestLC2201Examples(t *testing.T) {
	tests := []struct {
		n         int
		artifacts [][]int
		dig       [][]int
		want      int
	}{
		{
			n:         2,
			artifacts: [][]int{{0, 0, 0, 0}, {0, 1, 1, 1}},
			dig:       [][]int{{0, 0}, {0, 1}},
			want:      1,
		},
		{
			n:         2,
			artifacts: [][]int{{0, 0, 0, 0}, {0, 1, 1, 1}},
			dig:       [][]int{{0, 0}, {0, 1}, {1, 1}},
			want:      2,
		},
	}
	for i, test := range tests {
		got := digArtifacts(test.n, test.artifacts, test.dig)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
