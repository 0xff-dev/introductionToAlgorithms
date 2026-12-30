package leetcode

import (
	"testing"
)

func TestLC2047Examples(t *testing.T) {
	tests := []struct {
		sentence string
		want     int
	}{
		{
			sentence: "cat and  dog",
			want:     3,
		},
		{
			sentence: "!this  1-s b8d!",
			want:     0,
		},
		{
			sentence: "alice and  bob are playing stone-game10",
			want:     5,
		},
	}
	for i, test := range tests {
		got := countValidWords(test.sentence)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
