package leetcode

import (
	"testing"
)

func TestLC1079Examples(t *testing.T) {
	tests := []struct {
		tiles string
		want  int
	}{
		{
			tiles: "AAB",
			want:  8,
		},
		{
			tiles: "AAABBC",
			want:  188,
		},
		{
			tiles: "V",
			want:  1,
		},
	}
	for i, test := range tests {
		got := numTilePossibilities(test.tiles)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
